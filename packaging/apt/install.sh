#!/usr/bin/env bash
# Serica 语言包 apt 安装脚本
#
# 用法：
#   sudo ./install.sh          # 安装到 /usr/local
#   sudo ./install.sh /opt    # 安装到 /opt/serica
#
# 环境边界（D-0025）：本脚本在无网络环境下不可用（需下载 release 二进制）。
# 替代验证：检查脚本语法 + 模拟本地安装。
set -euo pipefail

PREFIX="${1:-/usr/local}"
VERSION="1.0.0"
ARCH="$(uname -m)"
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"

case "$OS" in
  linux)  PLATFORM="linux-${ARCH}" ;;
  darwin) PLATFORM="darwin-${ARCH}" ;;
  *)
    echo "错误：不支持的操作系统 $OS（本版只支持 linux/darwin）" >&2
    exit 1
    ;;
esac

case "$ARCH" in
  x86_64|amd64) ARCH_TAG="amd64" ;;
  aarch64|arm64) ARCH_TAG="arm64" ;;
  *)
    echo "错误：不支持的架构 $ARCH（本版支持 amd64/arm64）" >&2
    exit 1
    ;;
esac

URL="https://github.com/ntars/Serica/releases/download/v${VERSION}/serica-seed-${PLATFORM/-${ARCH}/-${ARCH_TAG}}"
DEST="${PREFIX}/bin/serica"

echo "安装 Serica v${VERSION} (${OS}/${ARCH_TAG})"
echo "  源：${URL}"
echo "  目标：${DEST}"

mkdir -p "$(dirname "$DEST")"

if command -v curl &>/dev/null; then
  curl -fSL -o "$DEST.tmp" "$URL"
elif command -v wget &>/dev/null; then
  wget -O "$DEST.tmp" "$URL"
else
  echo "错误：需要 curl 或 wget 下载二进制" >&2
  exit 1
fi

chmod +x "$DEST.tmp"
mv "$DEST.tmp" "$DEST"

echo "安装完成：${DEST}"
echo "验证：serica --version"
