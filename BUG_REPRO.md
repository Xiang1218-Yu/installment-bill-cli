# 缺陷复现说明

## 缺陷现象
客服导出的季度账单从 CSV 或 JSON 批量导入后，1200 元、4 期、年利率 12%、等额本金、payments_per_year=4 的首期利息变成了 12 元，APR 也像是按月算的；同样参数走单笔计算却正常。文件先不要改，帮我查清楚这条批量导入链路的根因。

## 触发方式
# 1. 进入分期账单项目；保持源码不变以复现季度导入被按月处理的现象。
cd /workplace/installment-bill-cli
# 2. target-verify：检查 CSV 与 JSON 的季度频率是否被保留；预期：含缺陷实现的首个断言失败。
go test -v -run '^TestQuarterlyBatchImportsPreservePaymentFrequency$' -count=20 ./...
# 3. 在正确实现上执行完整回归；预期：所有包通过。
go test ./...

## 触发后的实际错误输出

```text
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
=== RUN   TestQuarterlyBatchImportsPreservePaymentFrequency
    quarterly_import_test.go:25: CSV parsed payment frequency = 12, want 4
--- FAIL: TestQuarterlyBatchImportsPreservePaymentFrequency (0.00s)
FAIL
FAIL	installment-bill-cli	0.770s
FAIL
```
