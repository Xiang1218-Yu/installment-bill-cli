package main

// EqualPrincipalCalculator 等额本金：每期偿还本金相同，利息递减
type EqualPrincipalCalculator struct{}

func (EqualPrincipalCalculator) Name() string { return "equal_principal" }

// Calculate 计算等额本金还款计划
// 每期本金 = P / n，每期利息 = 剩余本金 * 月利率
func (EqualPrincipalCalculator) Calculate(cfg LoanConfig) (*Schedule, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	r := cfg.MonthlyRate()
	n := cfg.Periods
	P := cfg.Principal

	principalPart := P / float64(n)
	periods := make([]PeriodPayment, 0, n)
	remaining := P
	cumulative := 0.0

	for i := 1; i <= n; i++ {
		interest := remaining * r
		principal := principalPart
		// 末期修正，消除浮点尾差
		if i == n {
			principal = remaining
		}
		remaining -= principal
		if remaining < 0 {
			remaining = 0
		}
		payment := principal + interest
		// 使用四舍五入后的还款额累计，保证与 TotalPayment 一致
		paid := roundDownCents(payment)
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
		Method:        EqualPrincipalCalculator{}.Name(),
		Periods:       periods,
		TotalPayment:  totalPayment,
		TotalInterest: totalInterest,
	}, nil
}
