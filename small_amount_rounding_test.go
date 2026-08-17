package main

import "testing"

func TestSmallAmountSchedulesKeepDisplayedMoneyConsistent(t *testing.T) {
	cfg := LoanConfig{Principal: 1, Periods: 2, AnnualRate: 0.072, PaymentPerYear: 12}
	for _, calc := range []Calculator{EqualInstallmentCalculator{}, EqualPrincipalCalculator{}} {
		schedule, err := calc.Calculate(cfg)
		if err != nil {
			t.Fatalf("%s Calculate() error = %v", calc.Name(), err)
		}
		if len(schedule.Periods) != 2 {
			t.Fatalf("%s period count = %d, want 2", calc.Name(), len(schedule.Periods))
		}
		for _, payment := range schedule.Periods {
			if got, want := payment.Payment, roundMoney(payment.Principal+payment.Interest); got != want {
				t.Fatalf("%s period %d payment = %.2f, principal + interest = %.2f", calc.Name(), payment.Period, got, want)
			}
		}
		first := schedule.Periods[0]
		if first.Interest != 0.01 {
			t.Fatalf("%s first-period interest = %.2f, want 0.01", calc.Name(), first.Interest)
		}
		if got := schedule.Periods[len(schedule.Periods)-1].Remaining; got != 0 {
			t.Fatalf("%s final remaining = %.2f, want 0", calc.Name(), got)
		}
	}
}
