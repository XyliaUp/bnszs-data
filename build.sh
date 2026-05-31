#!/bin/bash

# 设置颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================"
echo -e "剑灵数据查询系统 - 编译脚本"
echo -e "========================================${NC}"

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo -e "${RED}[错误] 未找到Go环境，请先安装Go语言${NC}"
    exit 1
fi

echo -e "${GREEN}[信息] Go环境检查通过${NC}"
go version

# 设置编译参数
APP_NAME="bns-query"
BUILD_TIME=$(date '+%Y-%m-%d %H:%M:%S')
VERSION="1.0.0"

echo ""
echo -e "${YELLOW}[信息] 开始编译...${NC}"
echo -e "${YELLOW}[信息] 应用名称: ${APP_NAME}${NC}"
echo -e "${YELLOW}[信息] 版本: ${VERSION}${NC}"
echo -e "${YELLOW}[信息] 编译时间: ${BUILD_TIME}${NC}"

# 清理旧文件
echo ""
echo -e "${YELLOW}[信息] 清理旧文件...${NC}"
rm -f ${APP_NAME}-*
rm -f ${APP_NAME}

# 创建构建目录
mkdir -p build

# Windows 64位编译
echo -e "${YELLOW}[信息] 编译 Windows 64位版本...${NC}"
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -X 'main.Version=${VERSION}' -X 'main.BuildTime=${BUILD_TIME}'" -o build/${APP_NAME}-windows-amd64.exe main.go

if [ $? -ne 0 ]; then
    echo -e "${RED}[错误] Windows 64位编译失败${NC}"
    exit 1
fi

# Linux 64位编译
echo -e "${YELLOW}[信息] 编译 Linux 64位版本...${NC}"
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w -X 'main.Version=${VERSION}' -X 'main.BuildTime=${BUILD_TIME}'" -o build/${APP_NAME}-linux-amd64 main.go

if [ $? -ne 0 ]; then
    echo -e "${RED}[错误] Linux 64位编译失败${NC}"
    exit 1
fi

# macOS 64位编译 (Intel)
echo -e "${YELLOW}[信息] 编译 macOS 64位版本 (Intel)...${NC}"
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w -X 'main.Version=${VERSION}' -X 'main.BuildTime=${BUILD_TIME}'" -o build/${APP_NAME}-darwin-amd64 main.go

if [ $? -ne 0 ]; then
    echo -e "${RED}[错误] macOS Intel 64位编译失败${NC}"
    exit 1
fi

# macOS ARM64编译 (Apple Silicon)
echo -e "${YELLOW}[信息] 编译 macOS ARM64版本 (Apple Silicon)...${NC}"
GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w -X 'main.Version=${VERSION}' -X 'main.BuildTime=${BUILD_TIME}'" -o build/${APP_NAME}-darwin-arm64 main.go

if [ $? -ne 0 ]; then
    echo -e "${RED}[错误] macOS ARM64编译失败${NC}"
    exit 1
fi

# Linux ARM64编译
echo -e "${YELLOW}[信息] 编译 Linux ARM64版本...${NC}"
GOOS=linux GOARCH=arm64 go build -ldflags "-s -w -X 'main.Version=${VERSION}' -X 'main.BuildTime=${BUILD_TIME}'" -o build/${APP_NAME}-linux-arm64 main.go

if [ $? -ne 0 ]; then
    echo -e "${RED}[错误] Linux ARM64编译失败${NC}"
    exit 1
fi

# 创建当前平台的默认可执行文件
CURRENT_OS=$(uname -s | tr '[:upper:]' '[:lower:]')
CURRENT_ARCH=$(uname -m)

case $CURRENT_ARCH in
    x86_64)
        CURRENT_ARCH="amd64"
        ;;
    aarch64|arm64)
        CURRENT_ARCH="arm64"
        ;;
esac

case $CURRENT_OS in
    linux)
        cp build/${APP_NAME}-linux-${CURRENT_ARCH} ${APP_NAME}
        chmod +x ${APP_NAME}
        ;;
    darwin)
        cp build/${APP_NAME}-darwin-${CURRENT_ARCH} ${APP_NAME}
        chmod +x ${APP_NAME}
        ;;
esac

echo ""
echo -e "${GREEN}========================================"
echo -e "[成功] 编译完成！"
echo -e "========================================${NC}"
echo -e "${GREEN}生成的文件：${NC}"
echo -e "  - build/${APP_NAME}-windows-amd64.exe  (Windows 64位)"
echo -e "  - build/${APP_NAME}-linux-amd64        (Linux 64位)"
echo -e "  - build/${APP_NAME}-linux-arm64        (Linux ARM64)"
echo -e "  - build/${APP_NAME}-darwin-amd64       (macOS Intel)"
echo -e "  - build/${APP_NAME}-darwin-arm64       (macOS Apple Silicon)"
if [ -f ${APP_NAME} ]; then
    echo -e "  - ${APP_NAME}                          (当前平台默认)"
fi

echo ""
echo -e "${BLUE}运行方式：${NC}"
echo -e "  Windows: build/${APP_NAME}-windows-amd64.exe"
echo -e "  Linux:   ./build/${APP_NAME}-linux-amd64"
echo -e "  macOS:   ./build/${APP_NAME}-darwin-amd64"
if [ -f ${APP_NAME} ]; then
    echo -e "  当前平台: ./${APP_NAME}"
fi

echo ""
echo -e "${BLUE}访问地址: http://localhost:8081${NC}"
echo -e "${GREEN}========================================${NC}"

# 询问是否立即运行
if [ -f ${APP_NAME} ]; then
    echo ""
    read -p "是否立即运行服务器？(y/n): " choice
    case "$choice" in 
        y|Y|yes|YES ) 
            echo ""
            echo -e "${YELLOW}[信息] 启动服务器...${NC}"
            ./${APP_NAME}
            ;;
        * ) 
            echo ""
            echo -e "${YELLOW}[信息] 编译完成，可手动运行 ./${APP_NAME} 启动服务器${NC}"
            ;;
    esac
else
    echo ""
    echo -e "${YELLOW}[信息] 编译完成，请选择对应平台的可执行文件运行${NC}"
fi
