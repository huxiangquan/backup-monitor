package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"
)

const Version = "1.0.0"

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "config.json", "配置文件路径")
	once := flag.Bool("once", false, "只执行一次监控任务")
	version := flag.Bool("version", false, "显示版本信息")
	flag.Parse()

	// 显示版本信息
	if *version {
		fmt.Printf("Backup Monitor v%s\n", Version)
		return
	}

	// 加载配置
	fmt.Println("加载配置文件...")
	config, err := LoadConfig(*configPath)
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("配置加载成功")

	// 初始化日志
	fmt.Println("初始化日志...")
	logger, err := NewLogger(&config.Log)
	if err != nil {
		fmt.Printf("初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()
	fmt.Println("日志初始化成功")

	// 执行监控任务
	monitorTask := func() {
		fmt.Printf("\n========================================\n")
		fmt.Printf("开始执行监控任务: %s\n", time.Now().Format("2006-01-02 15:04:05"))
		fmt.Printf("========================================\n")

		// 监控所有目录
		results := MonitorAll(config.MonitorDirectories)

		// 输出结果
		successCount := 0
		for _, r := range results {
			if r.Success {
				successCount++
				fmt.Printf("✅ [%s] %s\n", r.Alias, r.Message)
			} else {
				fmt.Printf("❌ [%s] %s\n", r.Alias, r.Message)
			}
		}

		fmt.Printf("\n监控完成: 成功 %d/%d\n", successCount, len(results))

		// 记录日志
		if err := logger.Log(results); err != nil {
			fmt.Printf("记录日志失败: %v\n", err)
		}

		// 发送通知
		if err := Notify(results, config); err != nil {
			fmt.Printf("发送通知失败: %v\n", err)
		} else {
			fmt.Println("通知发送成功")
		}

		fmt.Println("========================================\n")
	}

	// 只执行一次
	if *once {
		monitorTask()
		return
	}

	// 创建定时任务
	fmt.Printf("创建定时任务: %s\n", config.Schedule)
	c := cron.New()
	_, err = c.AddFunc(config.Schedule, monitorTask)
	if err != nil {
		fmt.Printf("创建定时任务失败: %v\n", err)
		os.Exit(1)
	}

	// 启动定时任务
	c.Start()
	fmt.Println("定时任务已启动")

	// 立即执行一次
	monitorTask()

	// 等待退出信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n接收到退出信号，正在停止...")
	c.Stop()
	fmt.Println("程序已退出")
}
