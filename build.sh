#!/bin/bash

# Backup Monitor 编译脚本 (Linux/Mac)

set -e

echo "========================================"
echo "    Backup Monitor 编译脚本"
echo "========================================"
echo

# 检查是否安装了Go
if ! command -v go &> /dev/null; then
    echo "错误: 未检测到Go环境"
    echo "请先安装Go: https://golang.org/dl/"
    exit 1
fi

echo "检测到Go版本:"
go version
echo

# 下载依赖
echo "[1/3] 下载依赖..."
go mod download
echo "依赖下载完成"
echo

# 编译
echo "[2/3] 编译程序..."
BUILD_DIR="build"
BINARY_NAME="backup-monitor"

rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR"

# 根据操作系统编译
OS=$(uname -s)
ARCH=$(uname -m)

if [[ "$OS" == "Linux" ]]; then
    if [[ "$ARCH" == "x86_64" ]]; then
        echo "编译 Linux amd64 版本..."
        CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o "$BUILD_DIR/$BINARY_NAME" .
    elif [[ "$ARCH" == "aarch64" ]]; then
        echo "编译 Linux arm64 版本..."
        CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o "$BUILD_DIR/$BINARY_NAME" .
    fi
elif [[ "$OS" == "Darwin" ]]; then
    echo "编译 Darwin amd64 版本..."
    CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$BUILD_DIR/$BINARY_NAME" .
fi

if [ $? -ne 0 ]; then
    echo "编译失败"
    exit 1
fi

echo "编译完成: $BUILD_DIR/$BINARY_NAME"
echo

# 复制配置文件
echo "[3/3] 复制配置文件..."
if [ -f "config.json" ]; then
    cp config.json "$BUILD_DIR/"
else
    cp config.example.json "$BUILD_DIR/config.json"
fi
mkdir -p "$BUILD_DIR/logs"
chmod +x "$BUILD_DIR/$BINARY_NAME"
echo "配置文件已复制"
echo

echo "========================================"
echo "       编译完成！"
echo "========================================"
echo "输出目录: $BUILD_DIR/"
echo "可执行文件: $BINARY_NAME"
echo

# 询问是否运行
read -p "是否立即运行程序? [y/N]: " RUN_BIN
if [[ "$RUN_BIN" == "y" || "$RUN_BIN" == "Y" ]]; then
    cd "$BUILD_DIR"
    ./$BINARY_NAME -config config.json
fi
