package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrepayAfterUsesRequestedInstallmentAcrossBatchInputs(t *testing.T) {
	assertPrepayAfter := func(label string, inputs []LoanInput, want int) {
		t.Helper()
		results := BatchProcess(inputs, selectCalculator)
		if len(results) != 1 || results[0].Error != "" || results[0].Prepayment == nil {
			t.Fatalf("%s result = %#v, want successful prepayment", label, results)
		}
		if got := results[0].Prepayment.AfterPeriod; got != want {
			t.Fatalf("%s after_period = %d, want %d", label, got, want)
		}
	}

	direct := LoanInput{ID: "direct", Principal: 12000, Periods: 12, AnnualRate: 12, Method: "equal_installment", PaymentsPerYear: 12, PrepayAfter: 4, PrepayPenalty: 1}
	assertPrepayAfter("direct batch", []LoanInput{direct}, 4)

	dir := t.TempDir()
	csvPath := filepath.Join(dir, "loans.csv")
	if err := os.WriteFile(csvPath, []byte("id,principal,periods,annual_rate,method,payments_per_year,prepay_after,prepay_penalty\nfrom-csv,12000,12,12,equal_installment,12,4,1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	csvInputs, err := ReadInputsFromCSV(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	assertPrepayAfter("csv batch", csvInputs, 4)

	jsonPath := filepath.Join(dir, "loans.json")
	if err := os.WriteFile(jsonPath, []byte(`[{"id":"from-json","principal":12000,"periods":12,"annual_rate":12,"method":"equal_installment","payments_per_year":12,"prepay_after":4,"prepay_penalty":1}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	jsonInputs, err := ReadInputsFromJSON(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	assertPrepayAfter("json batch", jsonInputs, 4)
}
