@echo off
chcp 65001 >nul
REM 测试脚本 - 创建测试文件验证监控功能

setlocal enabledelayedexpansion

echo ========================================
echo    备份监控测试脚本
echo ========================================
echo.

REM 创建测试目录
set TEST_DIR=%CD%\test_backups
set TEST_SUBDIR1=%TEST_DIR%\database
set TEST_SUBDIR2=%TEST_DIR%\files
set TEST_SUBDIR3=%TEST_DIR%\configs

echo 创建测试目录...
if exist "%TEST_DIR%" rd /s /q "%TEST_DIR%"
mkdir "%TEST_SUBDIR1%" 2>nul
mkdir "%TEST_SUBDIR2%" 2>nul
mkdir "%TEST_SUBDIR3%" 2>nul

REM 获取今天日期
for /f "tokens=1-3 delims=/" %%a in ('date /t') do (
    set TODAY=%%c-%%a-%%b
)

REM 获取昨天日期
powershell -Command "(Get-Date).AddDays(-1).ToString('yyyy-MM-dd')" > yesterday.txt
set /p YESTERDAY=<yesterday.txt
del yesterday.txt

echo 今天日期: %TODAY%
echo 昨天日期: %YESTERDAY%
echo.

REM 创建测试文件
echo 创建测试文件...

REM 1. 创建今天修改的文件（用于date监控）
echo "database backup %TODAY%" > "%TEST_SUBDIR1%\backup_%TODAY%.sql"
echo "database backup %TODAY% 2" > "%TEST_SUBDIR1%\backup2_%TODAY%.sql"

REM 2. 创建今天日期的文件名（用于filename监控）
echo "file backup %TODAY%" > "%TEST_SUBDIR2%\files_%TODAY%.zip"
echo "file backup %TODAY% 2" > "%TEST_SUBDIR2%\files2_%TODAY%.zip"

REM 3. 创建昨天日期的文件
echo "config backup %YESTERDAY%" > "%TEST_SUBDIR3%\config_%YESTERDAY%.ini"

echo 测试文件创建完成
echo.

REM 创建测试配置文件
echo 创建测试配置文件...
(
echo {
echo   "schedule": "*/1 * * * *",
echo   "notification": {
echo     "dingtalk": {
echo       "enabled": false,
echo       "webhook": "",
echo       "secret": "",
echo       "keyword": "测试"
echo     },
echo     "wechat": {
echo       "enabled": false
echo     }
echo   },
echo   "log": {
echo     "enabled": true,
echo     "path": "./logs/test.log",
echo     "maxSize": 10,
echo     "maxBackups": 3
echo   },
echo   "monitorDirectories": [
echo     {
echo       "alias": "数据库备份-日期模式",
echo       "path": "%TEST_SUBDIR1%",
echo       "monitorType": "date",
echo       "daysRange": 0,
echo       "minFiles": 1,
echo       "enabled": true
echo     },
echo     {
echo       "alias": "文件备份-文件名模式",
echo       "path": "%TEST_SUBDIR2%",
echo       "monitorType": "filename",
echo       "daysRange": 0,
echo       "minFiles": 1,
echo       "enabled": true
echo     },
echo     {
echo       "alias": "配置备份-昨天",
echo       "path": "%TEST_SUBDIR3%",
echo       "monitorType": "filename",
echo       "daysRange": 1,
echo       "minFiles": 0,
echo       "enabled": true
echo     },
echo     {
echo       "alias": "不存在的目录",
echo       "path": "Z:\\not_exist",
echo       "monitorType": "date",
echo       "daysRange": 0,
echo       "minFiles": 1,
echo       "enabled": true
echo     }
echo   ]
echo }
) > test_config.json

echo 测试配置文件已创建
echo.

REM 运行测试
echo ========================================
echo 运行监控测试...
echo ========================================

if exist "build\backup-monitor.exe" (
    cd build
    ..\backup-monitor.exe -config ..\test_config.json -once
    cd ..
) else (
    echo 错误: 未找到编译的程序
    echo 请先运行 build.bat 编译程序
    pause
    exit /b 1
)

echo.
echo ========================================
echo 测试完成！
echo ========================================
echo.
echo 测试目录: %TEST_DIR%
echo 测试配置: test_config.json
echo 测试日志: build\logs\test.log
echo.

set /p CLEANUP="是否清理测试文件? [y/N]: "
if /i "%CLEANUP%"=="y" (
    rd /s /q "%TEST_DIR%"
    del test_config.json 2>nul
    rd /s /q "build\logs" 2>nul
    echo 测试文件已清理
)

pause
