package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// MonitorResult 监控结果
type MonitorResult struct {
	Alias        string
	Path         string
	Success      bool
	FileCount    int
	MatchedFiles []string
	ExpectedMin  int
	Message      string
	CheckTime    time.Time
}

// Monitor 监控单个目录
func Monitor(dir MonitorDirectory) (*MonitorResult, error) {
	result := &MonitorResult{
		Alias:       dir.Alias,
		Path:        dir.Path,
		CheckTime:   time.Now(),
		ExpectedMin: dir.MinFiles,
	}

	// 检查目录是否存在
	if _, err := os.Stat(dir.Path); os.IsNotExist(err) {
		result.Success = false
		result.Message = fmt.Sprintf("目录不存在: %s", dir.Path)
		return result, nil
	}

	// 计算目标日期
	targetDate := time.Now().AddDate(0, 0, -dir.DaysRange)

	// 扫描目录
	matchedFiles, err := scanDirectory(dir, targetDate)
	if err != nil {
		result.Success = false
		result.Message = fmt.Sprintf("扫描目录失败: %v", err)
		return result, nil
	}

	result.MatchedFiles = matchedFiles
	result.FileCount = len(matchedFiles)

	// 判断是否成功
	if dir.MinFiles == 0 {
		// 只要有符合条件文件就算成功
		result.Success = len(matchedFiles) > 0
		if result.Success {
			result.Message = fmt.Sprintf("找到 %d 个匹配文件", len(matchedFiles))
		} else {
			result.Message = "未找到匹配的文件"
		}
	} else {
		// 需要满足最小文件数
		result.Success = len(matchedFiles) >= dir.MinFiles
		if result.Success {
			result.Message = fmt.Sprintf("找到 %d 个匹配文件 (需要至少 %d 个)", len(matchedFiles), dir.MinFiles)
		} else {
			result.Message = fmt.Sprintf("找到 %d 个匹配文件，需要至少 %d 个", len(matchedFiles), dir.MinFiles)
		}
	}

	return result, nil
}

// scanDirectory 扫描目录
func scanDirectory(dir MonitorDirectory, targetDate time.Time) ([]string, error) {
	var matchedFiles []string

	err := filepath.Walk(dir.Path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 根据监控类型判断
		matched := false
		if dir.MonitorType == "date" {
			matched = checkByDate(info, targetDate)
		} else if dir.MonitorType == "filename" {
			matched = checkByFilename(info.Name(), targetDate)
		}

		if matched {
			matchedFiles = append(matchedFiles, path)
		}

		return nil
	})

	return matchedFiles, err
}

// checkByDate 按日期检查
func checkByDate(info os.FileInfo, targetDate time.Time) bool {
	fileDate := info.ModTime()
	fileDateStr := fileDate.Format("2006-01-02")
	targetDateStr := targetDate.Format("2006-01-02")

	return fileDateStr == targetDateStr
}

// checkByFilename 按文件名检查
func checkByFilename(filename string, targetDate time.Time) bool {
	dateStr := targetDate.Format("2006-01-02")

	// 尝试多种日期格式匹配
	dateFormats := []string{
		dateStr,                    // 2024-02-11
		strings.ReplaceAll(dateStr, "-", ""), // 20240211
		strings.ReplaceAll(dateStr, "-", "_"), // 2024_02_11
		targetDate.Format("20060102"),         // 20240211
		targetDate.Format("200601"),           // 202402
	}

	for _, format := range dateFormats {
		if strings.Contains(filename, format) {
			return true
		}
	}

	// 尝试正则匹配更多日期格式
	patterns := []string{
		`\d{4}-\d{2}-\d{2}`,    // 2024-02-11
		`\d{4}_\d{2}_\d{2}`,    // 2024_02_11
		`\d{8}`,               // 20240211
		`\d{4}\d{2}\d{2}`,     // 20240211
	}

	for _, pattern := range patterns {
		matched, _ := regexp.MatchString(pattern, filename)
		if matched {
			// 提取日期字符串并比较
			re := regexp.MustCompile(pattern)
			matches := re.FindAllString(filename, -1)
			for _, match := range matches {
				if strings.Contains(match, dateStr) ||
				   strings.Contains(strings.ReplaceAll(match, "-", ""), dateStr) ||
				   strings.Contains(strings.ReplaceAll(match, "_", ""), dateStr) {
					return true
				}
			}
		}
	}

	return false
}

// MonitorAll 监控所有目录
func MonitorAll(directories []MonitorDirectory) []*MonitorResult {
	results := make([]*MonitorResult, 0, len(directories))

	for _, dir := range directories {
		if !dir.Enabled {
			continue
		}

		result, err := Monitor(dir)
		if err != nil {
			result = &MonitorResult{
				Alias:     dir.Alias,
				Path:      dir.Path,
				Success:   false,
				Message:   fmt.Sprintf("监控失败: %v", err),
				CheckTime: time.Now(),
			}
		}

		results = append(results, result)
	}

	return results
}
