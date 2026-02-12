@echo off
chcp 65001 >nul
REM Backup Monitor Windows 服务安装脚本

setlocal enabledelayedexpansion

echo ========================================
echo  Backup Monitor 服务安装脚本
echo ========================================
echo.

REM 检查是否以管理员权限运行
net session >nul 2>&1
if errorlevel 1 (
    echo 错误: 请以管理员权限运行此脚本
    echo 右键点击脚本，选择"以管理员身份运行"
    pause
    exit /b 1
)

REM 检查编译目录
if not exist "build\backup-monitor.exe" (
    echo 错误: 未找到编译的程序
    echo 请先运行 build.bat 编译程序
    pause
    exit /b 1
)

REM 设置服务名称和路径
set SERVICE_NAME=BackupMonitor
set SERVICE_DISPLAY_NAME=Backup Monitor Service
set BIN_PATH=%CD%\build\backup-monitor.exe
set SERVICE_PATH="%BIN_PATH%" -config "%CD%\build\config.json"

echo 服务名称: %SERVICE_NAME%
echo 可执行文件: %BIN_PATH%
echo 配置文件: %CD%\build\config.json
echo.

REM 选择操作
echo 请选择操作:
echo 1. 安装服务
echo 2. 卸载服务
echo 3. 启动服务
echo 4. 停止服务
echo 5. 查看服务状态
set /p CHOICE="请选择 [1-5]: "

if "%CHOICE%"=="1" goto install
if "%CHOICE%"=="2" goto uninstall
if "%CHOICE%"=="3" goto start
if "%CHOICE%"=="4" goto stop
if "%CHOICE%"=="5" goto status

echo 无效的选择
pause
exit /b 1

:install
echo.
echo 正在安装服务...
sc create "%SERVICE_NAME%" binPath= %SERVICE_PATH% start= auto DisplayName= "%SERVICE_DISPLAY_NAME%"
if errorlevel 1 (
    echo 服务安装失败
    pause
    exit /b 1
)
echo 服务安装成功
echo.

REM 设置服务描述
sc description "%SERVICE_NAME%" "备份监控服务 - 监控目录备份状态并发送通知"

REM 询问是否立即启动
set /p START_NOW="是否立即启动服务? [y/N]: "
if /i "!START_NOW!"=="y" (
    net start "%SERVICE_NAME%"
    if errorlevel 1 (
        echo 服务启动失败
    ) else (
        echo 服务已启动
    )
)
goto end

:uninstall
echo.
echo 正在停止服务...
net stop "%SERVICE_NAME%" 2>nul
echo.
echo 正在卸载服务...
sc delete "%SERVICE_NAME%"
if errorlevel 1 (
    echo 服务卸载失败
    pause
    exit /b 1
)
echo 服务卸载成功
goto end

:start
echo.
echo 正在启动服务...
net start "%SERVICE_NAME%"
if errorlevel 1 (
    echo 服务启动失败
    pause
    exit /b 1
)
echo 服务已启动
goto end

:stop
echo.
echo 正在停止服务...
net stop "%SERVICE_NAME%"
if errorlevel 1 (
    echo 服务停止失败
    pause
    exit /b 1
)
echo 服务已停止
goto end

:status
echo.
echo 服务状态:
sc query "%SERVICE_NAME%"
goto end

:end
echo.
pause
