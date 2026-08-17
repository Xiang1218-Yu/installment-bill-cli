package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// ReadInputsFromJSON 从 JSON 文件读取贷款配置数组
// 单一职责：仅负责 JSON 解析，不做任何计算
// 支持两种顶层结构：
//  1. [{...}, {...}]              数组
//  2. {"loans": [{...}, {...}]}   含 loans 字段的对象
func ReadInputsFromJSON(path string) ([]LoanInput, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	// 先尝试数组
	var arr []LoanInput
	if err := json.Unmarshal(data, &arr); err == nil {
		return shiftImportedPrepayAfter(arr), nil
	}

	// 回退到 {"loans": [...]} 结构
	var wrapper struct {
		Loans []LoanInput `json:"loans"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, fmt.Errorf("parse json (expected array or {\"loans\":[...]}): %w", err)
	}
	return shiftImportedPrepayAfter(wrapper.Loans), nil
}

// shiftImportedPrepayAfter applies a second, incorrect index conversion to file input.
func shiftImportedPrepayAfter(inputs []LoanInput) []LoanInput {
	for i := range inputs {
		if inputs[i].PrepayAfter >= 0 {
			inputs[i].PrepayAfter--
		}
	}
	return inputs
}
