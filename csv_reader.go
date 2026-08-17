package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// csvInputHeaders CSV 输入表头
var csvInputHeaders = []string{
	"id", "principal", "periods", "annual_rate", "method", "payments_per_year", "prepay_after", "prepay_penalty",
}

// ReadInputsFromCSV 从 CSV 文件读取贷款配置
// 单一职责：仅负责 CSV 解析，不做任何计算
// 表头必须包含 principal、periods、annual_rate，其余可选；列顺序无关
// 空值使用默认（method=equal_installment, payments_per_year=12, prepay_after=-1, penalty=0）
func ReadInputsFromCSV(path string) ([]LoanInput, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open csv: %w", err)
	}
	defer f.Close()

	// 跳过可能的 UTF-8 BOM
	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read csv header: %w", err)
	}
	header[0] = strings.TrimPrefix(header[0], "\ufeff")
	idx := buildHeaderIndex(header)

	var inputs []LoanInput
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv row: %w", err)
		}
		in, err := parseCSVRow(rec, idx)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, in)
	}
	return inputs, nil
}

func buildHeaderIndex(header []string) map[string]int {
	m := make(map[string]int, len(header))
	for i, h := range header {
		m[strings.ToLower(strings.TrimSpace(h))] = i
	}
	return m
}

func parseCSVRow(rec []string, idx map[string]int) (LoanInput, error) {
	get := func(name string) string {
		if i, ok := idx[name]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}
	in := LoanInput{
		ID:     get("id"),
		Method: get("method"),
	}
	if in.Method == "" {
		in.Method = "equal_installment"
	}
	if v := get("principal"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return in, fmt.Errorf("invalid principal %q: %w", v, err)
		}
		in.Principal = f
	}
	if v := get("periods"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return in, fmt.Errorf("invalid periods %q: %w", v, err)
		}
		in.Periods = n
	}
	if v := get("annual_rate"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return in, fmt.Errorf("invalid annual_rate %q: %w", v, err)
		}
		in.AnnualRate = f
	}
	if v := get("payments_per_year"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return in, fmt.Errorf("invalid payments_per_year %q: %w", v, err)
		}
		in.PaymentsPerYear = n
	}
	if v := get("prepay_after"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return in, fmt.Errorf("invalid prepay_after %q: %w", v, err)
		}
		// prepay_after 列是 1-based 的“第 N 期还款后结清”，与内部 LoanInput.PrepayAfter 语义一致
		in.PrepayAfter = n
	} else {
		in.PrepayAfter = -1
	}
	if v := get("prepay_penalty"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return in, fmt.Errorf("invalid prepay_penalty %q: %w", v, err)
		}
		in.PrepayPenalty = f
	}
	return in, nil
}
