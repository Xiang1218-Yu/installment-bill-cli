# Installment Bill CLI

`installment-bill-cli` is a small Go command-line program for generating installment schedules. It supports equal-installment and equal-principal repayment methods, batch input from JSON or CSV, exported reports, APR calculation, and optional early-payoff estimates.

## Build and test

```bash
go build ./...
go test ./...
```

## Examples

```bash
go run . -principal 12000 -periods 12 -rate 12 -method equal_installment
go run . -input sample_input.json -output result.json
```
