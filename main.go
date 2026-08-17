package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("installment-bill-cli", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	// 单笔模式参数
	principal := fs.Float64("principal", 0, "账单金额（元，单笔模式必填）")
	periods := fs.Int("periods", 0, "分期数（单笔模式必填）")
	annualRatePct := fs.Float64("annual-rate", 0, "年化利率（百分比，如 12 表示 12%）")
	method := fs.String("method", "equal_installment", "计算方式：equal_installment（等额本息）| equal_principal（等额本金）")
	paymentsPerYear := fs.Int("payments-per-year", 12, "每年还款次数（按月=12，按季=4）")
	prepayAfter := fs.Int("prepay-after", -1, "提前还款：在第 N 期正常还款后一次性结清（-1 表示不计算）")
	prepayPenaltyPct := fs.Float64("prepay-penalty", 0, "提前还款违约金率（百分比，基于剩余本金）")

	// 批量导入/导出
	input := fs.String("input", "", "输入文件路径（.json 或 .csv），批量读取贷款配置")
	output := fs.String("output", "", "输出文件路径（.json 或 .csv），导出完整计算结果")

	// 兼容旧参数：单笔计划表 CSV
	csvPath := fs.String("csv", "", "（单笔模式）将分期计划表写入 CSV 文件路径")
	quiet := fs.Bool("quiet", false, "仅输出摘要，不打印完整计划表")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// 批量模式：从文件导入
	if *input != "" {
		return runBatch(*input, *output, *quiet)
	}

	// 单笔模式
	cfg := LoanConfig{
		Principal:      *principal,
		Periods:        *periods,
		AnnualRate:     *annualRatePct / 100.0,
		PaymentPerYear: *paymentsPerYear,
	}
	if err := cfg.Validate(); err != nil {
		fs.Usage()
		return err
	}

	calc, err := selectCalculator(*method)
	if err != nil {
		return err
	}

	schedule, err := calc.Calculate(cfg)
	if err != nil {
		return err
	}
	apr := ComputeAPR(CashFlowsFromSchedule(schedule), cfg.PaymentPerYear)

	printSummary(schedule, calc.Name(), apr)

	if *prepayAfter >= 0 {
		// *prepayAfter 是 1-based 的“第 N 期还款后结清”，与 ComputePrepayment.AfterPeriod 语义一致
		pre, err := ComputePrepayment(schedule, PrepayOptions{
			AfterPeriod: *prepayAfter,
			PenaltyRate: *prepayPenaltyPct / 100.0,
		})
		if err != nil {
			return err
		}
		printPrepayment(pre)
	}

	// 兼容旧 -csv：单笔计划表
	if *csvPath != "" {
		if err := writeSingleCSV(*csvPath, schedule); err != nil {
			return err
		}
		fmt.Printf("分期计划表已写入: %s\n", *csvPath)
	}

	// 新 -output：单笔结果导出（JSON 或 CSV）
	if *output != "" {
		result := LoanResult{
			ID:       "loan",
			Input:    LoanInput{Principal: *principal, Periods: *periods, AnnualRate: *annualRatePct, Method: *method, PaymentsPerYear: *paymentsPerYear, PrepayAfter: *prepayAfter, PrepayPenalty: *prepayPenaltyPct}.Normalize(),
			Schedule: schedule,
			APR:      apr,
		}
		if *prepayAfter >= 0 {
			pre, _ := ComputePrepayment(schedule, PrepayOptions{AfterPeriod: *prepayAfter, PenaltyRate: *prepayPenaltyPct / 100.0})
			result.Prepayment = pre
		}
		if err := exportResults(*output, []LoanResult{result}); err != nil {
			return err
		}
		fmt.Printf("计算结果已导出: %s\n", *output)
	}

	if *csvPath == "" && *output == "" && !*quiet {
		fmt.Println("\n分期计划表:")
		printScheduleTable(schedule)
	}

	return nil
}

// runBatch 批量模式：从文件读取 → 批量计算 → 终端摘要 → 可选导出
func runBatch(inputPath, outputPath string, quiet bool) error {
	inputs, err := readInputs(inputPath)
	if err != nil {
		return err
	}
	if len(inputs) == 0 {
		return fmt.Errorf("no loan inputs found in %s", inputPath)
	}

	results := BatchProcess(inputs, selectCalculator)

	printBatchSummary(results, quiet)

	if outputPath != "" {
		if err := exportResults(outputPath, results); err != nil {
			return err
		}
		fmt.Printf("批量结果已导出: %s（共 %d 笔）\n", outputPath, len(results))
	}
	return nil
}

// readInputs 按文件扩展名分发到对应解析器
func readInputs(path string) ([]LoanInput, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return ReadInputsFromJSON(path)
	case ".csv":
		return ReadInputsFromCSV(path)
	default:
		return nil, fmt.Errorf("unsupported input format %q (use .json or .csv)", filepath.Ext(path))
	}
}

// exportResults 按文件扩展名分发到对应写入器
func exportResults(path string, results []LoanResult) error {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return WriteResultsToJSON(path, results)
	case ".csv":
		return WriteResultsToCSV(path, results)
	default:
		return fmt.Errorf("unsupported output format %q (use .json or .csv)", filepath.Ext(path))
	}
}

func selectCalculator(method string) (Calculator, error) {
	switch strings.ToLower(method) {
	case "equal_installment", "ei":
		return EqualInstallmentCalculator{}, nil
	case "equal_principal", "ep":
		return EqualPrincipalCalculator{}, nil
	default:
		return nil, fmt.Errorf("unknown method %q (use equal_installment or equal_principal)", method)
	}
}

func printSummary(s *Schedule, method string, apr APRResult) {
	fmt.Printf("账单金额:        %.2f 元\n", s.Config.Principal)
	fmt.Printf("分期数:          %d 期\n", s.Config.Periods)
	fmt.Printf("名义年化利率:    %.4f%%\n", s.Config.AnnualRate*100)
	fmt.Printf("计算方式:        %s\n", method)
	fmt.Printf("每期还款额:      %.2f 元（首期，等额本金方式逐期递减）\n", firstPayment(s))
	fmt.Printf("总还款额:        %.2f 元\n", s.TotalPayment)
	fmt.Printf("总利息:          %.2f 元\n", s.TotalInterest)
	fmt.Printf("实际年化 (APR):  %.4f%%  (IRR月利率 %.4f%%)\n", apr.APR*100, apr.IRRMonthly*100)
}

func firstPayment(s *Schedule) float64 {
	if len(s.Periods) == 0 {
		return 0
	}
	return s.Periods[0].Payment
}

func printPrepayment(p *PrepaymentResult) {
	fmt.Println("\n提前还款测算:")
	fmt.Printf("  结清时点:           第 %d 期还款后\n", p.AfterPeriod)
	fmt.Printf("  一次性偿还本金:     %.2f 元\n", p.RemainingBalance)
	fmt.Printf("  违约金:             %.2f 元\n", p.Penalty)
	fmt.Printf("  提前结清总额:       %.2f 元\n", p.TotalEarlyPayoff)
	fmt.Printf("  原总利息:           %.2f 元\n", p.OriginalTotalInterest)
	fmt.Printf("  实际支付利息:       %.2f 元\n", p.NewTotalInterest)
	fmt.Printf("  节省利息:           %.2f 元\n", p.SavedInterest)
	fmt.Printf("  原总还款额:         %.2f 元\n", p.OriginalTotalPayment)
	fmt.Printf("  实际总支出:         %.2f 元\n", p.NewTotalPayment)
}

func printScheduleTable(s *Schedule) {
	fmt.Printf("%-6s %-12s %-12s %-12s %-12s %-12s\n",
		"期数", "还款总额", "偿还本金", "偿还利息", "剩余本金", "累计已还")
	for _, p := range s.Periods {
		fmt.Printf("%-6d %-12.2f %-12.2f %-12.2f %-12.2f %-12.2f\n",
			p.Period, p.Payment, p.Principal, p.Interest, p.Remaining, p.CumulativePaid)
	}
}

// printBatchSummary 批量结果终端摘要表
func printBatchSummary(results []LoanResult, quiet bool) {
	fmt.Printf("批量计算完成，共 %d 笔：\n\n", len(results))
	fmt.Printf("%-8s %-18s %-10s %-8s %-12s %-12s %-10s %-10s %s\n",
		"ID", "方式", "金额", "期数", "总还款", "总利息", "APR%", "节省利息", "状态")

	lines := Summarize(results)
	for _, l := range lines {
		status := "OK"
		if l.Error != "" {
			status = "错误: " + l.Error
		}
		saved := "-"
		if l.SavedInterest > 0 {
			saved = fmt.Sprintf("%.2f", l.SavedInterest)
		}
		fmt.Printf("%-8s %-18s %-10.2f %-8d %-12.2f %-12.2f %-10.4f %-10s %s\n",
			l.ID, l.Method, l.Principal, l.Periods, l.TotalPayment, l.TotalInterest, l.APRPct, saved, status)
	}

	if quiet {
		return
	}
	// 打印每笔明细计划表
	for _, r := range results {
		if r.Schedule == nil {
			continue
		}
		fmt.Printf("\n[%s] 分期计划表:\n", r.ID)
		printScheduleTable(r.Schedule)
		if r.Prepayment != nil {
			printPrepayment(r.Prepayment)
		}
	}
}

func writeSingleCSV(path string, s *Schedule) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create csv: %w", err)
	}
	defer f.Close()
	// UTF-8 BOM，便于 Excel 正确识别中文
	if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return fmt.Errorf("write bom: %w", err)
	}
	return WriteScheduleCSV(f, s)
}
