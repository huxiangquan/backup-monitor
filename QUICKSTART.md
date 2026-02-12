# 备份监控系统 - 快速开始指南

## 系统要求

- Windows 10/11 或 Windows Server 2016+
- Go 1.21+ (仅编译时需要)
- 网络连接 (用于发送通知)

## 安装步骤

### 第一步：编译程序

```bash
# 双击运行编译脚本
build.bat
```

编译成功后会在 `build/` 目录生成以下文件：
- `backup-monitor.exe` - 主程序
- `config.json` - 配置文件
- `logs/` - 日志目录

### 第二步：配置文件

编辑 `build/config.json`，根据需要修改以下内容：

#### 1. 设置定时任务

```json
{
  "schedule": "0 */6 * * *"
}
```

常用时间配置：
- `0 */6 * * *` - 每6小时
- `0 0 * * *` - 每天0点
- `*/30 * * * *` - 每30分钟
- `0 8,20 * * *` - 每天8点和20点

#### 2. 配置监控目录

```json
{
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

监控类型说明：

| 类型 | 说明 | daysRange 含义 |
|------|------|----------------|
| `date` | 按文件修改时间 | 0=当天, 1=昨天, 7=7天内 |
| `filename` | 按文件名包含日期 | 0=今天日期, 1=昨天日期 |

#### 3. 配置钉钉通知

1. 在钉钉群中添加"自定义机器人"
2. 获取Webhook URL
3. 可选：设置安全密钥

```json
{
  "dingtalk": {
    "enabled": true,
    "webhook": "https://oapi.dingtalk.com/robot/send?access_token=YOUR_TOKEN",
    "secret": "YOUR_SECRET",
    "keyword": "备份监控"
  }
}
```

### 第三步：测试运行

```bash
# 进入编译目录
cd build

# 只运行一次测试
backup-monitor.exe -once
```

检查输出和日志文件 `logs/backup_monitor.log`

### 第四步：正式运行

#### 方式1：手动运行
```bash
backup-monitor.exe
```

#### 方式2：Windows服务
```bash
# 以管理员身份运行
cd ..
install_service.bat
```

#### 方式3：任务计划程序
1. 打开"任务计划程序"
2. 创建基本任务
3. 触发器：按计划运行
4. 操作：启动程序 `backup-monitor.exe`

## 配置示例

### 示例1：监控今天备份
```json
{
  "alias": "数据库备份",
  "path": "D:\\backups\\db",
  "monitorType": "date",
  "daysRange": 0,
  "minFiles": 1,
  "enabled": true
}
```
说明：监控当天修改的文件，至少需要1个

### 示例2：监控昨天备份文件
```json
{
  "alias": "日志备份",
  "path": "E:\\logs\\archive",
  "monitorType": "filename",
  "daysRange": 1,
  "minFiles": 10,
  "enabled": true
}
```
说明：文件名包含昨天日期，至少需要10个文件

### 示例3：监控最近一周
```json
{
  "alias": "周备份",
  "path": "F:\\backup\\weekly",
  "monitorType": "date",
  "daysRange": 7,
  "minFiles": 0,
  "enabled": true
}
```
说明：7天内修改的文件，有任何就算成功

### 示例4：禁用某个监控
```json
{
  "alias": "临时监控",
  "path": "G:\\temp",
  "monitorType": "date",
  "daysRange": 0,
  "minFiles": 1,
  "enabled": false
}
```

## 文件名日期格式支持

程序支持以下日期格式自动识别：

- `2024-02-11`
- `20240211`
- `2024_02_11`
- `2024-02-11-backup.sql`
- `backup_20240211.zip`
- `db_2024_02_11.bak`

## 故障排查

### 问题1：监控失败
```
检查项：
- 目录路径是否正确（Windows路径用 \\）
- 是否有读取权限
- 目录是否存在
```

### 问题2：钉钉通知未发送
```
检查项：
- webhook地址是否正确
- 网络是否通畅
- 是否配置了正确的安全设置
```

### 问题3：文件名匹配不上
```
检查项：
- 文件名是否确实包含日期
- 日期格式是否在支持范围内
- 查看日志确认匹配了哪些文件
```

## 日志查看

日志位置：`logs/backup_monitor.log`

日志内容示例：
```
========================================
监控时间: 2024-02-11 14:30:00
========================================
[数据库备份] ✅ 成功
  路径: D:\backups\database
  检查时间: 2024-02-11 14:30:00
  文件数量: 2
  消息: 找到 2 个匹配文件
  匹配文件:
    - D:\backups\database\backup_2024-02-11.sql
    - D:\backups\database\backup2_2024-02-11.sql

[文件备份] ❌ 失败
  路径: E:\backups\files
  检查时间: 2024-02-11 14:30:00
  文件数量: 0
  消息: 未找到匹配的文件
```

## 安全建议

1. 不要将 `config.json` 上传到公共仓库（包含Webhook密钥）
2. 定期检查日志文件大小
3. 定期验证备份的可用性
4. 建议在非生产环境先测试

## 联系支持

如有问题，请检查：
1. README.md - 详细文档
2. config.example.json - 配置示例
3. 日志文件 - 错误信息

## 更新日志

### v1.0.0 (2024-02-11)
- 初始版本发布
- 支持date和filename两种监控模式
- 支持钉钉和微信通知
- 支持日志记录
- 支持Windows服务
