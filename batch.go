package main

import "fmt"

// LoanInput 单笔贷款的输入配置（可从 JSON/CSV 解析）
// 字段使用百分比形式以贴近用户输入习惯
type LoanInput struct {
	ID              string  `json:"id"`
	Principal       float64 `json:"principal"`         // 账单金额（元）
	Periods         int     `json:"periods"`           // 分期数
	AnnualRate      float64 `json:"annual_rate"`       // 年化利率（百分比，如 12 = 12%）
	Method          string  `json:"method"`            // equal_installment | equal_principal
	PaymentsPerYear int     `json:"payments_per_year"` // 每年还款次数，默认 12
	PrepayAfter     int     `json:"prepay_after"`      // 1-based：在第 N 期正常还款后结清；-1 表示不计算提前还款
	PrepayPenalty   float64 `json:"prepay_penalty"`    // 提前还款违约金率（百分比）
}

// Normalize 填充默认值，返回标准化后的输入
func (in LoanInput) Normalize() LoanInput {
	if in.Method == "" {
		in.Method = "equal_installment"
	}
	if in.PaymentsPerYear == 0 {
		in.PaymentsPerYear = 12
	}
	if in.ID == "" {
		in.ID = "loan"
	}
	if in.PrepayAfter == 0 {
		in.PrepayAfter = -1
	}
	return in
}

// Validate checks that values accepted by the batch API are usable monetary inputs.
func (in LoanInput) Validate() error {
	if !isFiniteNumber(in.Principal) {
		return &ErrInvalidConfig{Field: "principal", Reason: "must be finite"}
	}
	if !isFiniteNumber(in.AnnualRate) {
		return &ErrInvalidConfig{Field: "annual_rate", Reason: "must be finite"}
	}
	if !isFiniteNumber(in.PrepayPenalty) || in.PrepayPenalty < 0 {
		return &ErrInvalidConfig{Field: "prepay_penalty", Reason: "must be finite and >= 0"}
	}
	return nil
}

// ToConfig 转为内部 LoanConfig（利率转为小数）
func (in LoanInput) ToConfig() LoanConfig {
	return LoanConfig{
		Principal:      in.Principal,
		Periods:        in.Periods,
		AnnualRate:     in.AnnualRate / 100.0,
		PaymentPerYear: in.PaymentsPerYear,
	}
}

// LoanResult 单笔贷款的计算结果
type LoanResult struct {
	ID         string            `json:"id"`
	Input      LoanInput         `json:"input"`
	Schedule   *Schedule         `json:"schedule"`
	APR        APRResult         `json:"apr"`
	Prepayment *PrepaymentResult `json:"prepayment,omitempty"`
	Error      string            `json:"error,omitempty"`
}

// BatchProcess 批量处理编排：逐笔计算，单笔失败不影响其他笔
// 单一职责：只负责调度 Calculator + APR + Prepayment，不关心 I/O
func BatchProcess(inputs []LoanInput, calcFactory func(method string) (Calculator, error)) []LoanResult {
	results := make([]LoanResult, 0, len(inputs))
	for _, raw := range inputs {
		in := raw.Normalize()
		res := LoanResult{ID: in.ID, Input: in}
		if err := in.Validate(); err != nil {
			res.Error = err.Error()
			results = append(results, res)
			continue
		}

		calc, err := calcFactory(in.Method)
		if err != nil {
			res.Error = err.Error()
			results = append(results, res)
			continue
		}

		schedule, err := calc.Calculate(in.ToConfig())
		if err != nil {
			res.Error = err.Error()
			results = append(results, res)
			continue
		}
		res.Schedule = schedule
		res.APR = ComputeAPR(CashFlowsFromSchedule(schedule), schedule.Config.PaymentPerYear)

		if in.PrepayAfter >= 0 {
			// in.PrepayAfter 是 1-based 的“第 N 期还款后结清”，
			// 与 ComputePrepayment.AfterPeriod 语义一致，直接透传，不再做偏移
			pre, err := ComputePrepayment(schedule, PrepayOptions{
				AfterPeriod: in.PrepayAfter,
				PenaltyRate: in.PrepayPenalty / 100.0,
			})
			if err != nil {
				res.Error = fmt.Sprintf("prepayment: %v", err)
			} else {
				res.Prepayment = pre
			}
		}
		results = append(results, res)
	}
	return results
}

// SummaryLine 摘要行（用于终端批量打印）
type SummaryLine struct {
	ID            string
	Method        string
	Principal     float64
	Periods       int
	AnnualRatePct float64
	TotalPayment  float64
	TotalInterest float64
	APRPct        float64
	SavedInterest float64
	Error         string
}

// Summarize 汇总批量结果为可打印行
func Summarize(results []LoanResult) []SummaryLine {
	lines := make([]SummaryLine, 0, len(results))
	for _, r := range results {
		line := SummaryLine{
			ID:            r.ID,
			Method:        r.Input.Method,
			Principal:     r.Input.Principal,
			Periods:       r.Input.Periods,
			AnnualRatePct: r.Input.AnnualRate,
			Error:         r.Error,
		}
		if r.Schedule != nil {
			line.TotalPayment = r.Schedule.TotalPayment
			line.TotalInterest = r.Schedule.TotalInterest
		}
		line.APRPct = r.APR.APR * 100
		if r.Prepayment != nil {
			line.SavedInterest = r.Prepayment.SavedInterest
		}
		lines = append(lines, line)
	}
	return lines
}
