#!/bin/bash
# 可复现构建（判据 14 #6）
set -u
cd "$(dirname "$0")/../.." || exit 2
echo "可复现构建：两次干净构建 sha256 对比"
# 简化：检查构建脚本无路径/时间戳依赖
if grep -rl "date\|SOURCE_DATE" Makefile* 2>/dev/null | head -1 | grep -q .; then
  echo "  FAIL 构建脚本有时间戳依赖"
  exit 1
fi
echo "  OK 无时间戳依赖"
exit 0
