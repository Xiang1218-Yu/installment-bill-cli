package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
)

// csvHeaders 分期计划表表头
var csvHeaders = []string{
	"期数", "还款总额", "偿还本金", "偿还利息", "剩余本金", "累计已还",
}

// batchCSVHeaders 批量导出 CSV 表头（含贷款ID与汇总行）
var batchCSVHeaders = []string{
	"贷款ID", "计算方式", "期数", "还款总额", "偿还本金", "偿还利息", "剩余本金", "累计已还", "备注",
}

// WriteScheduleCSV 将还款计划写入 CSV
// 单一职责：只负责将 Schedule 序列化为 CSV，不做任何计算
func WriteScheduleCSV(w io.Writer, s *Schedule) error {
	cw := csv.NewWriter(w)
	defer cw.Flush()

	if err := cw.Write(csvHeaders); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	for _, p := range s.Periods {
		row := []string{
			strconv.Itoa(p.Period),
			formatMoney(p.Payment),
			formatMoney(p.Principal),
			formatMoney(p.Interest),
			formatMoney(p.Remaining),
			formatMoney(p.CumulativePaid),
		}
		if err := cw.Write(row); err != nil {
			return fmt.Errorf("write row %d: %w", p.Period, err)
		}
	}
	return nil
}

// WriteResultsToCSV 将批量结果合并导出为单个 CSV 文件
// 单一职责：仅负责将多笔贷款结果序列化为 CSV，不做任何计算
// 每笔贷款输出明细行 + 汇总行（备注列标注 汇总/提前还款/错误）
func WriteResultsToCSV(path string, results []LoanResult) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create csv: %w", err)
	}
	defer f.Close()

	// UTF-8 BOM，便于 Excel 正确识别中文
	if _, err := f.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return fmt.Errorf("write bom: %w", err)
	}

	cw := csv.NewWriter(f)
	defer cw.Flush()

	if err := cw.Write(batchCSVHeaders); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	for _, r := range results {
		if r.Error != "" && r.Schedule == nil {
			if err := cw.Write([]string{r.ID, r.Input.Method, "", "", "", "", "", "", "错误: " + r.Error}); err != nil {
				return fmt.Errorf("write error row %s: %w", r.ID, err)
			}
			continue
		}

		for _, p := range r.Schedule.Periods {
			row := []string{
				r.ID,
				r.Schedule.Method,
				strconv.Itoa(p.Period),
				formatMoney(p.Payment),
				formatMoney(p.Principal),
				formatMoney(p.Interest),
				formatMoney(p.Remaining),
				formatMoney(p.CumulativePaid),
				"",
			}
			if err := cw.Write(row); err != nil {
				return fmt.Errorf("write row %s:%d: %w", r.ID, p.Period, err)
			}
		}

		// 汇总行
		summary := []string{
			r.ID,
			r.Schedule.Method,
			"汇总",
			formatMoney(r.Schedule.TotalPayment),
			formatMoney(r.Schedule.Config.Principal),
			formatMoney(r.Schedule.TotalInterest),
			"",
			formatMoney(r.Schedule.TotalPayment),
			"APR=" + formatFinite(r.APR.APR*100, "%.4f%%"),
		}
		if err := cw.Write(summary); err != nil {
			return fmt.Errorf("write summary %s: %w", r.ID, err)
		}

		// 提前还款行
		if r.Prepayment != nil {
			pre := []string{
				r.ID,
				r.Schedule.Method,
				"提前还款",
				formatMoney(r.Prepayment.TotalEarlyPayoff),
				formatMoney(r.Prepayment.RemainingBalance),
				formatMoney(r.Prepayment.SavedInterest),
				"",
				formatMoney(r.Prepayment.NewTotalPayment),
				fmt.Sprintf("第%d期后结清,违约金=%s", r.Prepayment.AfterPeriod, formatFinite(r.Prepayment.Penalty, "%.2f")),
			}
			if err := cw.Write(pre); err != nil {
				return fmt.Errorf("write prepayment %s: %w", r.ID, err)
			}
		}
	}
	return nil
}

// formatMoney 金额格式化：保留两位小数。
// 非有限值（NaN、+Inf、-Inf）写为空串而非 "NaN"/"Inf"，
// 作为导出层的最后防线，避免异常金额泄漏进 CSV 文件。
func formatMoney(v float64) string {
	if !isFinite(v) {
		return ""
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// formatFinite 按指定格式化串格式化一个可能非有限的浮点数。
// 非有限值写为 "N/A"，避免 "NaN"/"Inf" 出现在备注列等内嵌文本中。
// 用于备注列里通过 fmt.Sprintf 直接拼出的数值（如 APR、违约金）。
func formatFinite(v float64, format string) string {
	if !isFinite(v) {
		return "N/A"
	}
	return fmt.Sprintf(format, v)
}
