# 缺陷复现说明

## 缺陷现象
批量导入里遇到 NaN、+Inf 这类特殊数值时，程序会继续生成带 NaN/Inf 的分期数据，提前还款违约金也能把异常值带进结果。请修复这个问题：批处理、直接计算和提前还款都不能接受非有限金额，导出的 CSV 也不要出现 NaN 或 Inf。修完后请跑测试确认没有回归。

## 触发方式
# 1. 进入账单计算项目；预期：以下命令针对同一份非有限数值用例执行。
cd /workplace/installment-bill-cli
# 2. target-verify：连续检查批处理和直接接口对 NaN、Inf 的拒绝行为；预期：含缺陷实现失败。
go test -v -run '^TestNonFinite' -count=20 ./...
# 3. 检查全部回归；预期：修复后的全部测试通过。
go test ./...

## 触发后的实际错误输出

```text
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8da300), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8da480), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8da600), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8da780), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8da900), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8daa80), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8dac00), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8dad80), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8daf00), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8db080), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8db200), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8db380), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8db500), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8db680), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8db800), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8db980), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8dbb00), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8dbc80), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89a8dbe00), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
=== RUN   TestNonFiniteBatchValuesAreRejectedBeforeReporting
    numeric_validation_test.go:21: nan-principal was accepted: main.LoanResult{ID:"nan-principal", Input:main.LoanInput{ID:"nan-principal", Principal:NaN, Periods:12, AnnualRate:12, Method:"equal_installment", PaymentsPerYear:12, PrepayAfter:-1, PrepayPenalty:0}, Schedule:(*main.Schedule)(0x6df89aa4c0c0), APR:main.APRResult{IRRMonthly:9.999999999920037, APR:3.1384283764462295e+12}, Prepayment:(*main.PrepaymentResult)(nil), Error:""}
--- FAIL: TestNonFiniteBatchValuesAreRejectedBeforeReporting (0.00s)
=== RUN   TestNonFiniteValuesAreRejectedByDirectAPIs
    numeric_validation_test.go:39: Calculate() accepted a NaN principal
--- FAIL: TestNonFiniteValuesAreRejectedByDirectAPIs (0.00s)
FAIL
FAIL	installment-bill-cli	0.002s
FAIL
```
