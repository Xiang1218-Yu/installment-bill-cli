package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// WriteResultsToJSON 将批量结果导出为 JSON 文件
// 单一职责：仅负责 JSON 序列化与文件写入
func WriteResultsToJSON(path string, results []LoanResult) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create json: %w", err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(results); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}
