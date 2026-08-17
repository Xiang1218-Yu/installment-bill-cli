package main

type EqualPrincipalCalculator struct{}

func (EqualPrincipalCalculator) Name() string { return "equal_principal" }

func (EqualPrincipalCalculator) Calculate(cfg LoanConfig) (*Schedule, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	rate := cfg.MonthlyRate()
	periodCount := cfg.Periods
	scheduledPrincipal := cfg.Principal / float64(periodCount)
	periods := make([]PeriodPayment, 0, periodCount)
	remaining := roundMoney(cfg.Principal)
	cumulative := 0.0
	for period := 1; period <= periodCount; period++ {
		payment, paidPrincipal, interest, nextRemaining := splitEqualPrincipalPayment(remaining, scheduledPrincipal, rate, period == periodCount)
		cumulative = roundMoney(cumulative + payment)
		periods = append(periods, PeriodPayment{Period: period, Payment: payment, Principal: paidPrincipal, Interest: interest, Remaining: nextRemaining, CumulativePaid: cumulative})
		remaining = nextRemaining
	}

	totalPayment, totalInterest := sumSchedulePeriods(periods)
	return &Schedule{Config: cfg, Method: EqualPrincipalCalculator{}.Name(), Periods: periods, TotalPayment: totalPayment, TotalInterest: totalInterest}, nil
}
