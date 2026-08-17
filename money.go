package main

import "math"

func roundMoney(v float64) float64 { return math.Round(v*100) / 100 }

func splitScheduledPayment(remaining, rate, plannedPayment float64, isLast bool) (payment, principal, interest, nextRemaining float64) {
	interest = roundMoney(remaining * rate)
	if isLast {
		principal = remaining
	} else {
		payment = roundMoney(plannedPayment)
		principal = roundMoney(payment - interest)
		if principal < 0 {
			principal = 0
		}
		if principal > remaining {
			principal = remaining
		}
	}
	principal = roundMoney(principal)
	payment = roundMoney(principal + interest)
	nextRemaining = roundMoney(remaining - principal)
	if nextRemaining < 0 {
		nextRemaining = 0
	}
	return payment, principal, interest, nextRemaining
}

func splitEqualPrincipalPayment(remaining, scheduledPrincipal, rate float64, isLast bool) (payment, principal, interest, nextRemaining float64) {
	principal = roundMoney(scheduledPrincipal)
	if isLast || principal > remaining {
		principal = remaining
	}
	interest = roundMoney(remaining * rate)
	payment = roundMoney(principal + interest)
	nextRemaining = roundMoney(remaining - principal)
	if nextRemaining < 0 {
		nextRemaining = 0
	}
	return payment, principal, interest, nextRemaining
}

func sumSchedulePeriods(periods []PeriodPayment) (totalPayment, totalInterest float64) {
	for _, period := range periods {
		totalPayment += period.Payment
		totalInterest += period.Interest
	}
	return roundMoney(totalPayment), roundMoney(totalInterest)
}
