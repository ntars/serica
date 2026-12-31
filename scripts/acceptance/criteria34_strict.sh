#!/bin/bash
# SC-07 判据 3/4 严格口径门禁（待做清单 §2.20 SC-07 ③）：
#   判据 3 零外部工具链构建 + 判据 4 自研编译链闭环，必须在下面三项全部为真时才算 PASS：
#     A 自研链产物可运行：./serica build examples/位运算示例.serica --target arm64 产物运行输出 1/7/6
#     B 构建链零外部工具链：Makefile 无 go/cc/rustc/clang/gcc 调用
#     C compiler/ 零桩 + 构建护栏：scripts/acceptance/selfcontained.sh 通过
#   任一不满足即 FAIL（exit 1）。当前 2026-12-31 实测：A/B/C 全 FAIL（诚实 FAIL）。
# 红探针：scripts/acceptance/sc07_red_probe.sh（verify_claims 对「判据3/4 改回 PASS」输出打红）。
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 2

[ -x ./serica ] || { echo "criteria34_strict: FAIL（缺 ./serica）"; exit 2; }
fail=0
echo "== 判据3/4 严格口径（SC-07）：A 自研链产物可运行 + B 零外部工具链 + C compiler 零桩 =="

# A 自研链产物可运行
tmpbin=$(mktemp /tmp/criteria34-bin.XXXXXX)
tmplog=$(mktemp /tmp/criteria34-build.XXXXXX)
rm -f "$tmpbin"
./serica build examples/位运算示例.serica --target arm64 -o "$tmpbin" >"$tmplog" 2>&1
build_rc=$?
if [ -x "$tmpbin" ]; then
  out=$("$tmpbin" 2>/dev/null); run_rc=$?
  got=$(printf '%s' "$out" | tr '\n' ' ' | sed 's/ *$//')
else
  run_rc=127
  got="产物未生成"
fi
if [ "$build_rc" -eq 0 ] && [ "$run_rc" -eq 0 ] && [ "$got" = "1 7 6" ]; then
  echo "  A PASS: 自研 arm64 链产物可运行（输出 1/7/6）"
else
  echo "  A FAIL: 自研 arm64 链产物不可运行（build_rc=${build_rc} run_rc=${run_rc} 输出「${got}」）"
  tail -4 "$tmplog" | sed 's/^/    /'
  fail=1
fi
rm -f "$tmpbin" "$tmplog"

# B 构建链零外部工具链
hits=$(grep -nE '\$\(GO\)|\bgo build\b|\bgo run\b|\$\(CC\)|\bclang\b|\brustc\b|\bgcc\b' Makefile 2>/dev/null || true)
if [ -z "$hits" ]; then
  echo "  B PASS: Makefile 构建链无外部工具链调用"
else
  echo "  B FAIL: Makefile 仍调用外部工具链（判据 3 零外部工具链未达成）："
  printf '%s\n' "$hits" | sed 's/^/    /'
  fail=1
fi

# C compiler 零桩 + SC-02 构建护栏（复用 selfcontained.sh）
sclog=$(mktemp /tmp/criteria34-selfcontained.XXXXXX)
if bash scripts/acceptance/selfcontained.sh >"$sclog" 2>&1; then
  echo "  C PASS: selfcontained.sh 通过"
else
  echo "  C FAIL: selfcontained.sh 未通过（compiler 仍有占位/桩字样或构建护栏缺失）："
  grep -E 'FAIL|total:' "$sclog" | head -20 | sed 's/^/    /'
  fail=1
fi
rm -f "$sclog"

echo ""
if [ "$fail" -eq 0 ]; then
  echo "criteria34_strict: PASS（自研链产物可运行 + 零外部工具链 + 零桩）"
  exit 0
fi
echo "criteria34_strict: FAIL（判据 3/4 严格口径未达成：自研链产物不可运行 / 仍依赖外部工具链 / compiler 有桩）"
exit 1
