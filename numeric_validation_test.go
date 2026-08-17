package main

import (
	"bytes"
	"math"
	"testing"
)

func TestNonFiniteBatchValuesAreRejectedBeforeReporting(t *testing.T) {
	inputs := []LoanInput{
		{ID: "nan-principal", Principal: math.NaN(), Periods: 12, AnnualRate: 12, Method: "equal_installment"},
		{ID: "infinite-rate", Principal: 1000, Periods: 12, AnnualRate: math.Inf(1), Method: "equal_principal"},
		{ID: "nan-penalty", Principal: 1000, Periods: 12, AnnualRate: 12, Method: "equal_installment", PrepayAfter: 1, PrepayPenalty: math.NaN()},
	}
	results := BatchProcess(inputs, selectCalculator)
	if len(results) != len(inputs) {
		t.Fatalf("result count = %d, want %d", len(results), len(inputs))
	}
	for _, result := range results {
		if result.Error == "" {
			t.Fatalf("%s was accepted: %#v", result.ID, result)
		}
		if result.Schedule != nil || result.Prepayment != nil {
			t.Fatalf("%s retained computed financial data after validation failure: %#v", result.ID, result)
		}
	}

	var out bytes.Buffer
	if err := WriteScheduleCSV(&out, &Schedule{Periods: []PeriodPayment{{Period: 1, Payment: math.NaN()}}}); err != nil {
		t.Fatalf("WriteScheduleCSV() error = %v", err)
	}
	if bytes.Contains(out.Bytes(), []byte("NaN")) || bytes.Contains(out.Bytes(), []byte("Inf")) {
		t.Fatalf("CSV leaked a non-finite monetary value: %q", out.String())
	}
}

func TestNonFiniteValuesAreRejectedByDirectAPIs(t *testing.T) {
	if _, err := (EqualInstallmentCalculator{}).Calculate(LoanConfig{Principal: math.NaN(), Periods: 3, PaymentPerYear: 12}); err == nil {
		t.Fatal("Calculate() accepted a NaN principal")
	}
	if _, err := (EqualPrincipalCalculator{}).Calculate(LoanConfig{Principal: 1000, Periods: 3, AnnualRate: math.Inf(1), PaymentPerYear: 12}); err == nil {
		t.Fatal("Calculate() accepted an infinite annual rate")
	}

	schedule, err := (EqualInstallmentCalculator{}).Calculate(LoanConfig{Principal: 1000, Periods: 3, AnnualRate: 0.12, PaymentPerYear: 12})
	if err != nil {
		t.Fatalf("setup Calculate() error = %v", err)
	}
	if _, err := ComputePrepayment(schedule, PrepayOptions{AfterPeriod: 1, PenaltyRate: math.NaN()}); err == nil {
		t.Fatal("ComputePrepayment() accepted a NaN penalty rate")
	}
}
