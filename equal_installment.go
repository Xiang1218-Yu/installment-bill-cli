package main

import "math"

// EqualInstallmentCalculator 等额本息：每期还款额相同
type EqualInstallmentCalculator struct{}

func (EqualInstallmentCalculator) Name() string { return "equal_installment" }

// Calculate 计算等额本息还款计划
// 每期还款 M = P * r * (1+r)^n / ((1+r)^n - 1)
func (EqualInstallmentCalculator) Calculate(cfg LoanConfig) (*Schedule, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	r := cfg.MonthlyRate()
	n := cfg.Periods
	P := cfg.Principal

	var monthlyPayment float64
	if r == 0 {
		// 零利率：均分本金
		monthlyPayment = P / float64(n)
	} else {
		pow := math.Pow(1+r, float64(n))
		monthlyPayment = P * r * pow / (pow - 1)
	}

	periods := make([]PeriodPayment, 0, n)
	remaining := P
	cumulative := 0.0

	for i := 1; i <= n; i++ {
		interest := remaining * r
		// 末期修正，消除浮点尾差
		principal := monthlyPayment - interest
		if i == n {
			principal = remaining
			monthlyPayment = principal + interest
		}
		remaining -= principal
		if remaining < 0 {
			remaining = 0
		}
		// 使用四舍五入后的还款额累计，保证与 TotalPayment 一致
		paid := roundDownCents(monthlyPayment)
		cumulative += paid

		periods = append(periods, PeriodPayment{
			Period:         i,
			Payment:        paid,
			Principal:      roundDownCents(principal),
			Interest:       roundDownCents(interest),
			Remaining:      roundDownCents(remaining),
			CumulativePaid: roundDownCents(cumulative),
		})
	}

	totalPayment, totalInterest := summarize(periods, P)
	return &Schedule{
		Config:        cfg,
		Method:        EqualInstallmentCalculator{}.Name(),
		Periods:       periods,
		TotalPayment:  totalPayment,
		TotalInterest: totalInterest,
	}, nil
}

// round2 保留两位小数（金额单位：元）
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// summarize 汇总总还款额与总利息
func summarize(periods []PeriodPayment, principal float64) (totalPayment, totalInterest float64) {
	for _, p := range periods {
		totalPayment += p.Payment
		totalInterest += p.Interest
	}
	totalPayment = roundDownCents(totalPayment)
	totalInterest = roundDownCents(totalInterest)
	return
}
