package main

import (
	"math"
	"testing"
)

func TestEqualInstallmentScheduleBalancesAndTotals(t *testing.T) {
	calc := EqualInstallmentCalculator{}
	schedule, err := calc.Calculate(LoanConfig{
		Principal:      12000,
		Periods:        12,
		AnnualRate:     0.12,
		PaymentPerYear: 12,
	})
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}
	if len(schedule.Periods) != 12 {
		t.Fatalf("period count = %d, want 12", len(schedule.Periods))
	}
	if got := schedule.Periods[len(schedule.Periods)-1].Remaining; got != 0 {
		t.Fatalf("last remaining balance = %.2f, want 0", got)
	}
	if schedule.TotalPayment <= schedule.Config.Principal || schedule.TotalInterest <= 0 {
		t.Fatalf("unexpected totals: payment=%.2f interest=%.2f", schedule.TotalPayment, schedule.TotalInterest)
	}
}

func TestBatchProcessReturnsIndependentResults(t *testing.T) {
	inputs := []LoanInput{
		{ID: "valid", Principal: 1000, Periods: 2, AnnualRate: 12, Method: "equal_principal"},
		{ID: "invalid", Principal: -1, Periods: 2, AnnualRate: 12, Method: "equal_principal"},
	}
	results := BatchProcess(inputs, selectCalculator)
	if len(results) != 2 {
		t.Fatalf("result count = %d, want 2", len(results))
	}
	if results[0].Error != "" || results[0].Schedule == nil {
		t.Fatalf("valid input result = %#v, want calculated schedule", results[0])
	}
	if results[1].Error == "" || results[1].Schedule != nil {
		t.Fatalf("invalid input result = %#v, want isolated error", results[1])
	}
}

func TestAPRForZeroRateScheduleIsNearZero(t *testing.T) {
	calc := EqualInstallmentCalculator{}
	schedule, err := calc.Calculate(LoanConfig{Principal: 1200, Periods: 12, PaymentPerYear: 12})
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}
	apr := ComputeAPR(CashFlowsFromSchedule(schedule), 12)
	if math.Abs(apr.APR) > 1e-8 {
		t.Fatalf("APR = %g, want near zero", apr.APR)
	}
}
