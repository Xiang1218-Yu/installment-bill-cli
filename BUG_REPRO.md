# 缺陷复现说明

## Bug 是什么

批量 JSON、CSV、直接批处理和单笔命令行入口对 `prepay_after` 重复执行期数换算，导致用户指定“第 N 期还款后结清”时，提前结清结果落在更早期次。

## 如何触发

go test ./... -run TestPrepayAfterUsesRequestedInstallmentAcrossBatchInputs -count=20

## 错误信息

```text
--- FAIL: TestPrepayAfterUsesRequestedInstallmentAcrossBatchInputs (0.00s)
    prepay_after_semantics_test.go:22: direct batch after_period = 3, want 4
FAIL
FAIL	installment-bill-cli	0.795s
FAIL
```
