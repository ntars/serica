#!/bin/bash
# compiler/names 层 acceptance 占位（一.2.1 #3）
# 全层 Serica 化后激活；当前仅检查目录存在 + README 有内容
set -e
cd "$(dirname "$0")/../.."
[ -d "compiler/names" ] || { echo "names 层 FAIL（目录不存在）"; exit 1; }
[ -f "compiler/names/README.md" ] || { echo "names 层 FAIL（README 缺失）"; exit 1; }
[ "$(wc -l < compiler/names/README.md)" -gt 5 ] || { echo "names 层 FAIL（README 过短）"; exit 1; }
echo "names 层占位：PASS（目录 + README 就绪，待 Serica 实现）"
