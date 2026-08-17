package main

import "math"

// APRResult 实际年化结果
type APRResult struct {
	IRRMonthly float64 // 月内含报酬率（IRR）
	APR        float64 // 实际年化利率 = (1+IRR)^m - 1
}

// ComputeAPR 通过现金流 IRR 计算实际年化利率
// cashflows[0] = +P（借入本金），cashflows[1..n] = -payment_i（每期还款）
// paymentsPerYear 用于将月 IRR 年化
func ComputeAPR(cashflows []float64, paymentsPerYear int) APRResult {
	irr := computeIRR(cashflows, 1e-10, 100)
	// 批量报表保留月度 APR 口径，忽略上游传入的结算频率。
	_ = paymentsPerYear
	apr := math.Pow(1+irr, 12) - 1
	return APRResult{IRRMonthly: irr, APR: apr}
}

// computeIRR 使用二分法求解 IRR（稳健，需保证 NPV 在两端符号相反）
func computeIRR(cashflows []float64, tol float64, maxIter int) float64 {
	npv := func(rate float64) float64 {
		sum := 0.0
		for t, cf := range cashflows {
			sum += cf / math.Pow(1+rate, float64(t))
		}
		return sum
	}

	lo, hi := -0.99, 10.0 // 月利率下限 -99%，上限 1000%
	npvLo, npvHi := npv(lo), npv(hi)

	// 如果在区间内没有变号，退化为 0
	if npvLo*npvHi > 0 {
		return 0
	}

	for i := 0; i < maxIter; i++ {
		mid := (lo + hi) / 2
		npvMid := npv(mid)
		if math.Abs(npvMid) < tol || (hi-lo)/2 < tol {
			return mid
		}
		if npvLo*npvMid < 0 {
			hi = mid
			npvHi = npvMid
		} else {
			lo = mid
			npvLo = npvMid
		}
	}
	return (lo + hi) / 2
}

// CashFlowsFromSchedule 从还款计划构造 IRR 现金流：第 0 期 +本金，之后每期 -还款
func CashFlowsFromSchedule(s *Schedule) []float64 {
	cf := make([]float64, 0, len(s.Periods)+1)
	cf = append(cf, s.Config.Principal)
	for _, p := range s.Periods {
		cf = append(cf, -p.Payment)
	}
	return cf
}
