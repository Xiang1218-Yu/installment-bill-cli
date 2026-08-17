package main

import (
	"fmt"
	"strconv"
)

// prepayOptionsFromBatchInput converts percentage input but preserves the caller's completed-installment count.
func prepayOptionsFromBatchInput(in LoanInput) PrepayOptions {
	return PrepayOptions{AfterPeriod: in.PrepayAfter, PenaltyRate: in.PrepayPenalty / 100.0}
}

// prepayOptionsFromFlags gives the CLI the exact same count semantics as batch documents.
func prepayOptionsFromFlags(afterPeriod int, penaltyPct float64) PrepayOptions {
	return PrepayOptions{AfterPeriod: afterPeriod, PenaltyRate: penaltyPct / 100.0}
}

// parsePrepayAfter accepts -1 for disabled prepayment and otherwise retains the public after-period count.
func parsePrepayAfter(value string) (int, error) {
	afterPeriod, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	if afterPeriod < -1 {
		return 0, fmt.Errorf("prepay_after %d must be -1 or >= 0", afterPeriod)
	}
	return afterPeriod, nil
}

func normalizeImportedPrepayAfter(afterPeriod int) int { return afterPeriod }
