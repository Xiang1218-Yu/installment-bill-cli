package main

import (
	"fmt"
	"math"
)

// LoanConfig 贷款输入参数配置
type LoanConfig struct {
	Principal      float64 // 账单金额（本金）
	Periods        int     // 分期数
	AnnualRate     float64 // 名义年化利率（小数，如 0.12 表示 12%）
	PaymentPerYear int     // 每年还款次数（按月分期=12）
}

// MonthlyRate 月利率
func (c LoanConfig) MonthlyRate() float64 {
	return c.AnnualRate / float64(c.PaymentPerYear)
}

// PeriodPayment 每期还款明细
type PeriodPayment struct {
	Period         int     // 期数（从 1 开始）
	Payment        float64 // 当期总还款额
	Principal      float64 // 当期偿还本金
	Interest       float64 // 当期偿还利息
	Remaining      float64 // 还款后剩余本金
	CumulativePaid float64 // 累计已还总额
}

// Schedule 分期计划
type Schedule struct {
	Config        LoanConfig
	Method        string // 计算方式："equal_installment" 或 "equal_principal"
	Periods       []PeriodPayment
	TotalPayment  float64 // 总还款额
	TotalInterest float64 // 总利息
}

// Calculator 分期计算器接口（单一职责：只负责生成还款计划）
type Calculator interface {
	Calculate(cfg LoanConfig) (*Schedule, error)
	Name() string
}

// ErrInvalidConfig 参数错误
type ErrInvalidConfig struct{ Field, Reason string }

func (e *ErrInvalidConfig) Error() string {
	return fmt.Sprintf("invalid config: %s %s", e.Field, e.Reason)
}

// Validate 校验输入参数
func (c LoanConfig) Validate() error {
	if !isFiniteNumber(c.Principal) || c.Principal <= 0 {
		return &ErrInvalidConfig{Field: "principal", Reason: "must be finite and > 0"}
	}
	if c.Periods <= 0 {
		return &ErrInvalidConfig{Field: "periods", Reason: "must be > 0"}
	}
	if !isFiniteNumber(c.AnnualRate) || c.AnnualRate < 0 {
		return &ErrInvalidConfig{Field: "annual_rate", Reason: "must be finite and >= 0"}
	}
	if c.PaymentPerYear <= 0 {
		return &ErrInvalidConfig{Field: "payment_per_year", Reason: "must be > 0"}
	}
	return nil
}

func isFiniteNumber(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
