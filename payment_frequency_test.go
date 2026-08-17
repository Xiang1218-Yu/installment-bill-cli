package main

import "testing"

func TestBatchKeepsConfiguredPaymentFrequency(t *testing.T) {
	input := LoanInput{
		ID:              "quarterly",
		Principal:       1200,
		Periods:         4,
		AnnualRate:      12,
		Method:          "equal_principal",
		PaymentsPerYear: 4,
		PrepayAfter:     -1,
	}
	results := BatchProcess([]LoanInput{input}, selectCalculator)
	if len(results) != 1 || results[0].Error != "" || results[0].Schedule == nil {
		t.Fatalf("BatchProcess() result = %#v, want one calculated schedule", results)
	}
	result := results[0]
	if result.Input.PaymentsPerYear != 4 {
		t.Fatalf("normalized payment frequency = %d, want 4", result.Input.PaymentsPerYear)
	}
	if got := result.Schedule.Config.PaymentPerYear; got != 4 {
		t.Fatalf("schedule payment frequency = %d, want 4", got)
	}
	if got := result.Schedule.Periods[0].Interest; got != 36 {
		t.Fatalf("first-period interest = %.2f, want 36.00 for a quarterly 12%% loan", got)
	}
}
