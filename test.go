package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	// 测试读取配置文件
	data, err := os.ReadFile("config.json")
	if err != nil {
		fmt.Printf("读取文件失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("文件大小: %d 字节\n", len(data))
	fmt.Printf("文件前100字节: %s\n", string(data[:min(100, len(data))]))

	// 测试解析JSON
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		fmt.Printf("JSON解析失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("JSON解析成功")
	fmt.Printf("schedule: %v\n", result["schedule"])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
