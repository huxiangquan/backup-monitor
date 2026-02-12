@echo off
chcp 65001 >nul
REM Backup Monitor 编译脚本

setlocal enabledelayedexpansion

echo ========================================
echo    Backup Monitor 编译脚本
echo ========================================
echo.

REM 检查是否安装了Go
where go >nul 2>&1
if errorlevel 1 (
    echo 错误: 未检测到Go环境
    echo 请先安装Go: https://golang.org/dl/
    pause
    exit /b 1
)

echo 检测到Go版本:
go version
echo.

REM 下载依赖
echo [1/3] 下载依赖...
go mod download
if errorlevel 1 (
    echo 下载依赖失败
    pause
    exit /b 1
)
echo 依赖下载完成
echo.

REM 编译
echo [2/3] 编译程序...
set BUILD_DIR=build
set BINARY_NAME=backup-monitor.exe

if exist "%BUILD_DIR%" rd /s /q "%BUILD_DIR%"
mkdir "%BUILD_DIR%"

REM 编译Windows版本
echo 编译 Windows amd64 版本...
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w" -o "%BUILD_DIR%\%BINARY_NAME%" .
if errorlevel 1 (
    echo 编译失败
    pause
    exit /b 1
)
echo 编译完成: %BUILD_DIR%\%BINARY_NAME%
echo.

REM 复制配置文件
echo [3/3] 复制配置文件...
copy config.json "%BUILD_DIR%\" >nul
if not exist "config.json" (
    copy config.example.json "%BUILD_DIR%\config.json" >nul
)
mkdir "%BUILD_DIR%\logs"
echo 配置文件已复制
echo.

echo ========================================
echo       编译完成！
echo ========================================
echo 输出目录: %BUILD_DIR%\
echo 可执行文件: %BINARY_NAME%
echo.

REM 询问是否运行
set /p RUN_BIN="是否立即运行程序? [y/N]: "
if /i "!RUN_BIN!"=="y" (
    cd "%BUILD_DIR%"
    start "%BINARY_NAME%" %BINARY_NAME% -config config.json
)

pause
