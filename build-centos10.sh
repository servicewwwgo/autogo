#!/bin/bash

# CentOS Stream 10 构建脚本
# 用于在 Windows 上交叉编译或在 Linux 上直接编译

set -e

echo "=========================================="
echo "CentOS Stream 10 构建脚本"
echo "=========================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo -e "${RED}错误: 未找到 Go 编译器，请先安装 Go 1.24+${NC}"
    exit 1
fi

# 检查 Go 版本
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo -e "${GREEN}检测到 Go 版本: ${GO_VERSION}${NC}"

# 设置构建参数
BUILD_TYPE="${1:-static}"  # static 或 dynamic，默认为 static
OUTPUT_NAME="node-centos10"

if [ "$BUILD_TYPE" = "static" ]; then
    echo -e "${YELLOW}使用静态链接构建...${NC}"
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
        -a \
        -installsuffix cgo \
        -ldflags '-extldflags "-static"' \
        -o ${OUTPUT_NAME} \
        main.go
elif [ "$BUILD_TYPE" = "dynamic" ]; then
    echo -e "${YELLOW}使用动态链接构建...${NC}"
    GOOS=linux GOARCH=amd64 go build \
        -o ${OUTPUT_NAME}-dynamic \
        main.go
    OUTPUT_NAME="${OUTPUT_NAME}-dynamic"
else
    echo -e "${RED}错误: 未知的构建类型: ${BUILD_TYPE}${NC}"
    echo "用法: $0 [static|dynamic]"
    exit 1
fi

# 检查构建结果
if [ -f "$OUTPUT_NAME" ]; then
    FILE_SIZE=$(ls -lh "$OUTPUT_NAME" | awk '{print $5}')
    echo -e "${GREEN}=========================================="
    echo -e "构建成功！"
    echo -e "输出文件: ${OUTPUT_NAME}"
    echo -e "文件大小: ${FILE_SIZE}"
    echo -e "==========================================${NC}"
    
    # 显示文件信息
    echo ""
    echo "文件信息:"
    file "$OUTPUT_NAME"
    echo ""
    
    # 显示 ELF 信息（如果可用）
    if command -v readelf &> /dev/null; then
        echo "ELF 信息:"
        readelf -h "$OUTPUT_NAME" | grep -E "Class|Machine|OS/ABI" || true
    fi
else
    echo -e "${RED}错误: 构建失败，未找到输出文件${NC}"
    exit 1
fi

