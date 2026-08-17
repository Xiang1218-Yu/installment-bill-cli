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
	PrepayAfter     int     `json:"prepay_after"`      // -1 表示不计算提前还款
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

// Validate 校验单笔贷款输入中的财务数值。
// 金额、利率、违约金率必须为有限值（非 NaN、非 Inf）且在合理区间内，
// 否则在进入计算前整笔贷款即被判定为错误，避免异常值通过分期明细、
// 提前还款违约金或导出结果扩散。
func (in LoanInput) Validate() error {
	if !isFinite(in.Principal) || in.Principal <= 0 {
		return &ErrInvalidConfig{Field: "principal", Reason: "must be a finite number > 0"}
	}
	if in.Periods <= 0 {
		return &ErrInvalidConfig{Field: "periods", Reason: "must be > 0"}
	}
	if !isFinite(in.AnnualRate) || in.AnnualRate < 0 {
		return &ErrInvalidConfig{Field: "annual_rate", Reason: "must be a finite number >= 0"}
	}
	if in.PaymentsPerYear <= 0 {
		return &ErrInvalidConfig{Field: "payments_per_year", Reason: "must be > 0"}
	}
	// PrepayAfter/PrepayPenalty 仅在请求提前还款（PrepayAfter >= 0）时校验
	if in.PrepayAfter >= 0 {
		if !isFinite(in.PrepayPenalty) || in.PrepayPenalty < 0 {
			return &ErrInvalidConfig{Field: "prepay_penalty", Reason: "must be a finite number >= 0"}
		}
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

		// 在任何计算之前校验输入：非有限金额/利率/违约金率会污染分期明细、
		// APR 与提前还款结果，整笔贷款直接判错，不保留部分计算数据。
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
