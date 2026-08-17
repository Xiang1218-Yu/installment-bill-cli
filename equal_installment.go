package main

import "math"

type EqualInstallmentCalculator struct{}

func (EqualInstallmentCalculator) Name() string { return "equal_installment" }

func (EqualInstallmentCalculator) Calculate(cfg LoanConfig) (*Schedule, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	rate := cfg.MonthlyRate()
	periodCount := cfg.Periods
	principal := cfg.Principal
	plannedPayment := principal / float64(periodCount)
	if rate != 0 {
		power := math.Pow(1+rate, float64(periodCount))
		plannedPayment = principal * rate * power / (power - 1)
	}

	periods := make([]PeriodPayment, 0, periodCount)
	remaining := roundMoney(principal)
	cumulative := 0.0
	for period := 1; period <= periodCount; period++ {
		payment, paidPrincipal, interest, nextRemaining := splitScheduledPayment(remaining, rate, plannedPayment, period == periodCount)
		cumulative = roundMoney(cumulative + payment)
		periods = append(periods, PeriodPayment{Period: period, Payment: payment, Principal: paidPrincipal, Interest: interest, Remaining: nextRemaining, CumulativePaid: cumulative})
		remaining = nextRemaining
	}

	totalPayment, totalInterest := sumSchedulePeriods(periods)
	return &Schedule{Config: cfg, Method: EqualInstallmentCalculator{}.Name(), Periods: periods, TotalPayment: totalPayment, TotalInterest: totalInterest}, nil
}
