# Backup Monitor - 备份监控系统

Windows平台的备份监控工具，用于自动监控目录备份状态并发送通知。

## 功能特性

- ✅ 多目录监控支持
- ✅ 两种监控模式：按文件日期、按文件名包含日期
- ✅ 文件数量验证
- ✅ 钉钉机器人通知
- ✅ 微信企业号通知
- ✅ 详细日志记录
- ✅ 灵活的定时任务配置
- ✅ Windows服务支持

## 监控模式说明

### 1. 按日期监控 (date)
检查文件的修改时间：
- `daysRange: 0` - 检查当天修改的文件
- `daysRange: 1` - 检查1天前修改的文件
- 以此类推...

### 2. 按文件名监控 (filename)
检查文件名是否包含日期：
- `daysRange: 0` - 文件名包含当天日期 (如: 2024-02-11)
- `daysRange: 1` - 文件名包含昨天日期
- 支持多种日期格式：`2024-02-11`、`20240211`、`2024_02_11` 等

### 文件数量验证
- `minFiles: 0` - 只要有符合条件的文件就算成功
- `minFiles: N` - 需要至少N个符合条件的文件才算成功

## 快速开始

### 1. 安装Go环境
下载并安装Go: https://golang.org/dl/

### 2. 编译程序
```bash
# Windows
build.bat

# Linux/Mac
chmod +x build.sh
./build.sh
```

### 3. 配置文件
编辑 `build/config.json`：

```json
{
  "schedule": "0 */6 * * *",
  "notification": {
    "dingtalk": {
      "enabled": true,
      "webhook": "https://oapi.dingtalk.com/robot/send?access_token=YOUR_TOKEN",
      "secret": "YOUR_SECRET",
      "keyword": "备份监控"
    }
  },
  "monitorDirectories": [
    {
      "alias": "数据库备份",
      "path": "D:\\backups\\database",
      "monitorType": "date",
      "daysRange": 0,
      "minFiles": 1,
      "enabled": true
    }
  ]
}
```

### 4. 运行程序
```bash
# 手动运行一次
backup-monitor.exe -once

# 按配置定时运行
backup-monitor.exe

# 指定配置文件
backup-monitor.exe -config myconfig.json
```

## 配置说明

### 定时任务配置 (schedule)
使用cron表达式格式，例如：
- `0 */6 * * *` - 每6小时执行一次
- `0 0 * * *` - 每天零点执行
- `0 */1 * * *` - 每小时执行
- `*/30 * * * *` - 每30分钟执行

### 钉钉通知配置
1. 在钉钉群中添加"自定义机器人"
2. 获取Webhook地址
3. 如果启用安全设置，配置关键词或加签密钥
4. 填入配置文件

### 微信通知配置
1. 注册微信企业号
2. 创建应用获取AgentId和Secret
3. 填入CorpId和ToUser（支持@all或用户ID）

## Windows服务安装

### 使用安装脚本
```bash
# 以管理员身份运行
install_service.bat
```

### 手动安装
```bash
# 安装服务
sc create BackupMonitor binPath= "C:\path\to\backup-monitor.exe -config config.json" start= auto

# 启动服务
net start BackupMonitor

# 停止服务
net stop BackupMonitor

# 卸载服务
sc delete BackupMonitor
```

## 命令行参数

```
-config string
    配置文件路径 (默认: config.json)
-once
    只执行一次监控任务
-version
    显示版本信息
```

## 日志文件

日志保存在 `logs/backup_monitor.log`，包含：
- 监控时间
- 每个目录的检查结果
- 匹配的文件列表
- 失败原因

日志轮转：
- 单个文件最大 10MB
- 最多保留5个备份

## 使用示例

### 示例1：监控当天备份
```json
{
  "alias": "今日备份",
  "path": "D:\\backups\\today",
  "monitorType": "date",
  "daysRange": 0,
  "minFiles": 1
}
```

### 示例2：监控昨天的备份文件
```json
{
  "alias": "昨日备份",
  "path": "D:\\backups\\yesterday",
  "monitorType": "filename",
  "daysRange": 1,
  "minFiles": 5
}
```

### 示例3：监控最近7天内的任意备份
```json
{
  "alias": "周备份",
  "path": "D:\\backups\\weekly",
  "monitorType": "date",
  "daysRange": 7,
  "minFiles": 0
}
```

## 文件结构

```
backup-monitor/
├── config.json              # 配置文件
├── config.example.json      # 配置示例
├── main.go                  # 主程序
├── config.go                # 配置解析
├── monitor.go               # 监控逻辑
├── notifier.go              # 通知发送
├── logger.go                # 日志记录
├── go.mod                   # Go依赖
├── build.bat                # Windows编译脚本
├── build.sh                 # Linux/Mac编译脚本
├── install_service.bat      # Windows服务安装脚本
└── build/                   # 编译输出目录
    ├── backup-monitor.exe
    ├── config.json
    └── logs/
```

## 依赖项

- Go 1.21+
- github.com/robfig/cron/v3 - 定时任务

## 故障排查

### 问题1：监控失败
- 检查目录路径是否正确
- 检查是否有访问权限
- 查看日志文件了解详细错误

### 问题2：通知未发送
- 检查Webhook地址是否正确
- 检查网络连接
- 查看程序输出日志

### 问题3：文件名匹配失败
- 确认文件名包含的日期格式
- 查看日志中的匹配文件列表

## 注意事项

⚠️ **重要提示**

- Windows路径使用双反斜杠 `\\`
- 配置文件使用UTF-8编码
- 定时任务时间使用服务器时间
- 建议先使用 `-once` 参数测试配置

## 开发计划

- [ ] 支持邮件通知
- [ ] 支持Telegram通知
- [ ] Web管理界面
- [ ] 监控数据统计
- [ ] 历史趋势图表

## 许可证

MIT License

## 免责声明

本工具仅用于监控备份状态，不保证100%备份完整性。请定期手动验证备份数据的可用性。
