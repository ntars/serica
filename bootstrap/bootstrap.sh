#!/bin/bash
# Serica 源文件结构检查（非自举，§2.2 #2 / 第 704 轮更名）
# 本脚本只验证 compiler/ 各篇源文件结构（篇名/字数/函数数），不产出链接产物。
# 真自举链（判据 3/4）归待做清单 §2.1.3，未达成前不存在「自举链闭合」宣称。
# 用法：bash bootstrap/bootstrap.sh
set -e
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "=== 第 1 步：cc 编译 bootstrap.c → bootstrap-compiler ==="
cc -O1 bootstrap/bootstrap.c -o bootstrap/bootstrap-compiler
echo "    bootstrap-compiler 已生成 ($(stat -f%z bootstrap/bootstrap-compiler) 字节)"

echo "=== 第 2 步：bootstrap-compiler 编译 compiler/ 36 篇 ==="
./bootstrap/bootstrap-compiler compiler/ c bootstrap/serica-seed

echo "=== 第 3 步：说明 serica-seed 来源（非自举产物）==="
if [ -x bootstrap/serica-seed ]; then
    echo "    serica-seed 可执行 ($(stat -f%z bootstrap/serica-seed) 字节)"
    echo "    注：serica-seed 是 Go 种子的冻结二进制（archive/seed 构建），不是自举产物。"
    echo "    源文件结构检查完成（非自举；真自举归 §2.1.3）"
else
    echo "    serica-seed 不存在"
    echo "    源文件结构检查完成（非自举；真自举归 §2.1.3）"
fi
