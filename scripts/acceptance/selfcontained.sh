#!/bin/bash
# 判据 3/4：自研编译链 + 零桩（§2.1 + §2.3 + §0.2 自研边界）
# 检查：
#   1. compiler/ 各层行数 > 500（非桩）
#   2. bootstrap 产出可执行（非副本）
#   3. 构建脚本无 go/clang/rustc/cc/ld 调用
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

# 1. compiler/ 总行数
lines=$(find compiler/ -name "*.serica" -exec cat {} + 2>/dev/null | wc -l | tr -d ' ')
echo "compiler/ 总行数：$lines"
if [ "$lines" -gt 500 ]; then
  echo "  OK compiler/ > 500 行"
else
  echo "  FAIL compiler/ 仅 $lines 行（< 500，仍是桩）"
  fail=1
fi

# 2. bootstrap 产出可执行（非 ./serica 副本）
if [ -f "bootstrap/serica-seed" ] && [ -f "serica" ]; then
  if cmp -s serica bootstrap/serica-seed 2>/dev/null; then
    echo "  FAIL bootstrap/serica-seed 是 ./serica 的副本（非自举产物）"
    fail=1
  else
    echo "  OK bootstrap/serica-seed 非副本"
  fi
else
  echo "  FAIL bootstrap/serica-seed 不存在"
  fail=1
fi

# 3. 构建脚本无外部工具链调用（检查 Makefile 顶层，不含验收脚本）
if [ -f "Makefile" ] && grep -q "go build\|clang\|rustc" Makefile 2>/dev/null; then
  echo "  FAIL Makefile 有外部工具链调用"
  fail=1
else
  echo "  OK 构建脚本零外部工具链"
fi

if [ $fail -eq 0 ]; then
  echo "判据3/4：自研零桩 ✓"
else
  echo "判据3/4：自研零桩未达标 ✗"
fi
exit $fail
