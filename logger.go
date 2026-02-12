package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Logger 日志记录器
type Logger struct {
	enabled bool
	path    string
	file    *os.File
}

// NewLogger 创建日志记录器
func NewLogger(config *LogConfig) (*Logger, error) {
	logger := &Logger{
		enabled: config.Enabled,
		path:    config.Path,
	}

	if !config.Enabled {
		return logger, nil
	}

	// 确保日志目录存在
	logDir := filepath.Dir(config.Path)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("创建日志目录失败: %w", err)
	}

	// 打开日志文件
	file, err := os.OpenFile(config.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件失败: %w", err)
	}

	logger.file = file

	// 检查日志文件大小，进行轮转
	if err := logger.rotateIfNeeded(config.MaxSize, config.MaxBackups); err != nil {
		fmt.Printf("日志轮转失败: %v\n", err)
	}

	return logger, nil
}

// Close 关闭日志记录器
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// rotateIfNeeded 如需要则轮转日志
func (l *Logger) rotateIfNeeded(maxSizeMB int, maxBackups int) error {
	if l.file == nil {
		return nil
	}

	fileInfo, err := l.file.Stat()
	if err != nil {
		return err
	}

	// 检查文件大小 (MB转换为字节)
	maxSize := int64(maxSizeMB) * 1024 * 1024
	if fileInfo.Size() < maxSize {
		return nil
	}

	// 关闭当前文件
	l.file.Close()

	// 轮转日志文件
	for i := maxBackups; i > 0; i-- {
		oldPath := fmt.Sprintf("%s.%d", l.path, i)
		newPath := fmt.Sprintf("%s.%d", l.path, i+1)

		if i == maxBackups {
			os.Remove(oldPath)
		} else {
			if _, err := os.Stat(oldPath); err == nil {
				os.Rename(oldPath, newPath)
			}
		}
	}

	// 将当前日志文件重命名为 .1
	os.Rename(l.path, l.path+".1")

	// 创建新日志文件
	file, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	l.file = file
	return nil
}

// Log 记录日志
func (l *Logger) Log(results []*MonitorResult) error {
	if !l.enabled || l.file == nil {
		return nil
	}

	var buffer bytes.Buffer

	// 写入日志头
	buffer.WriteString("\n========================================\n")
	buffer.WriteString(fmt.Sprintf("监控时间: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	buffer.WriteString("========================================\n")

	// 写入每个监控结果
	for _, r := range results {
		status := "❌ 失败"
		if r.Success {
			status = "✅ 成功"
		}

		buffer.WriteString(fmt.Sprintf("[%s] %s\n", r.Alias, status))
		buffer.WriteString(fmt.Sprintf("  路径: %s\n", r.Path))
		buffer.WriteString(fmt.Sprintf("  检查时间: %s\n", r.CheckTime.Format("2006-01-02 15:04:05")))
		buffer.WriteString(fmt.Sprintf("  文件数量: %d\n", r.FileCount))
		buffer.WriteString(fmt.Sprintf("  消息: %s\n", r.Message))

		if len(r.MatchedFiles) > 0 {
			buffer.WriteString("  匹配文件:\n")
			for _, file := range r.MatchedFiles {
				buffer.WriteString(fmt.Sprintf("    - %s\n", file))
			}
		}
		buffer.WriteString("\n")
	}

	// 写入文件
	if _, err := l.file.WriteString(buffer.String()); err != nil {
		return err
	}

	return l.file.Sync()
}
