package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestQuarterlyBatchImportsPreservePaymentFrequency(t *testing.T) {
	temp := t.TempDir()
	csvPath := filepath.Join(temp, "quarterly.csv")
	if err := os.WriteFile(csvPath, []byte("id,principal,periods,annual_rate,method,payments_per_year,prepay_after,prepay_penalty\nquarterly-csv,1200,4,12,equal_principal,4,-1,0\n"), 0o600); err != nil {
		t.Fatalf("write CSV fixture: %v", err)
	}
	jsonPath := filepath.Join(temp, "quarterly.json")
	if err := os.WriteFile(jsonPath, []byte(`{"loans":[{"id":"quarterly-json","principal":1200,"periods":4,"annual_rate":12,"method":"equal_principal","payments_per_year":4,"prepay_after":-1,"prepay_penalty":0}]}`), 0o600); err != nil {
		t.Fatalf("write JSON fixture: %v", err)
	}

	csvInputs, err := ReadInputsFromCSV(csvPath)
	if err != nil {
		t.Fatalf("ReadInputsFromCSV() error = %v", err)
	}
	assertQuarterlyBatchResult(t, "CSV", csvInputs)

	jsonInputs, err := ReadInputsFromJSON(jsonPath)
	if err != nil {
		t.Fatalf("ReadInputsFromJSON() error = %v", err)
	}
	assertQuarterlyBatchResult(t, "JSON", jsonInputs)
}

func assertQuarterlyBatchResult(t *testing.T, source string, inputs []LoanInput) {
	t.Helper()
	if len(inputs) != 1 {
		t.Fatalf("%s input count = %d, want 1", source, len(inputs))
	}
	if got := inputs[0].PaymentsPerYear; got != 4 {
		t.Fatalf("%s parsed payment frequency = %d, want 4", source, got)
	}

	results := BatchProcess(inputs, selectCalculator)
	if len(results) != 1 || results[0].Error != "" || results[0].Schedule == nil {
		t.Fatalf("%s BatchProcess() result = %#v, want one calculated schedule", source, results)
	}
	result := results[0]
	if got := result.Input.PaymentsPerYear; got != 4 {
		t.Fatalf("%s normalized payment frequency = %d, want 4", source, got)
	}
	if got := result.Schedule.Config.PaymentPerYear; got != 4 {
		t.Fatalf("%s schedule payment frequency = %d, want 4", source, got)
	}
	if got := result.Schedule.Periods[0].Interest; got != 36 {
		t.Fatalf("%s first-period interest = %.2f, want 36.00 for a quarterly 12%% loan", source, got)
	}
	wantAPR := math.Pow(1.03, 4) - 1
	if math.Abs(result.APR.APR-wantAPR) > 1e-8 {
		t.Fatalf("%s APR = %.10f, want %.10f using quarterly annualization", source, result.APR.APR, wantAPR)
	}
}
