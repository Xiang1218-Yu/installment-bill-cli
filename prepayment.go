package main

import "fmt"

// PrepaymentResult 提前还款结果
type PrepaymentResult struct {
	AfterPeriod           int     // 在第几期正常还款后提前结清
	RemainingBalance      float64 // 提前还款需一次性偿还的剩余本金
	Penalty               float64 // 提前还款违约金
	TotalEarlyPayoff      float64 // 提前结清总额 = 剩余本金 + 违约金
	OriginalTotalInterest float64 // 不提前还款的总利息
	NewTotalInterest      float64 // 提前还款后实际支付的总利息
	SavedInterest         float64 // 节省的利息
	OriginalTotalPayment  float64 // 不提前还款的总还款额
	NewTotalPayment       float64 // 提前还款后实际总支出（含违约金）
}

// PrepayOptions 提前还款可选项
type PrepayOptions struct {
	AfterPeriod int     // 在第几期还款后提前结清（1..n-1）
	PenaltyRate float64 // 提前还款违约金率（基于剩余本金，0 表示无违约金）
}

// ComputePrepayment 基于完整还款计划计算提前还款结果
// 单一职责：只做提前还款的财务测算，不修改原计划
func ComputePrepayment(s *Schedule, opt PrepayOptions) (*PrepaymentResult, error) {
	if s == nil {
		return nil, fmt.Errorf("schedule must not be nil")
	}
	if !isFiniteNumber(opt.PenaltyRate) || opt.PenaltyRate < 0 {
		return nil, fmt.Errorf("penalty_rate must be finite and >= 0")
	}
	if opt.AfterPeriod < 0 || opt.AfterPeriod >= len(s.Periods) {
		return nil, fmt.Errorf("after_period %d out of range (0..%d)",
			opt.AfterPeriod, len(s.Periods)-1)
	}
	// 提前还款时点：第 afterPeriod 期还款完成后
	remaining := 0.0
	if opt.AfterPeriod > 0 {
		remaining = s.Periods[opt.AfterPeriod-1].Remaining
	} else {
		remaining = s.Config.Principal
	}

	penalty := remaining * opt.PenaltyRate

	// 实际已付利息（第 1..afterPeriod 期）
	newTotalInterest := 0.0
	alreadyPaid := 0.0
	for i := 0; i < opt.AfterPeriod; i++ {
		newTotalInterest += s.Periods[i].Interest
		alreadyPaid += s.Periods[i].Payment
	}

	saved := s.TotalInterest - newTotalInterest
	totalEarlyPayoff := remaining + penalty
	newTotalPayment := alreadyPaid + totalEarlyPayoff

	return &PrepaymentResult{
		AfterPeriod:           opt.AfterPeriod,
		RemainingBalance:      roundDownCents(remaining),
		Penalty:               roundDownCents(penalty),
		TotalEarlyPayoff:      roundDownCents(totalEarlyPayoff),
		OriginalTotalInterest: roundDownCents(s.TotalInterest),
		NewTotalInterest:      roundDownCents(newTotalInterest),
		SavedInterest:         roundDownCents(saved),
		OriginalTotalPayment:  roundDownCents(s.TotalPayment),
		NewTotalPayment:       roundDownCents(newTotalPayment),
	}, nil
}
