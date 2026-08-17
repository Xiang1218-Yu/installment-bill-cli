package main

import "math"

// isFinite 判断浮点数是否为有限值（非 NaN、非 +Inf、非 -Inf）
// 金额、利率等财务数值必须有限，否则会通过计算污染最终结果。
func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
