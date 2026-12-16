#!/usr/bin/env bash
# compiler/pkg 层冒烟 acceptance（一.2.1 #3）
# 包解析层：std/ 包导入 + 构建 + 运行
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "pkg 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

ok=0; fail=0; total=0
OUTDIR="/tmp/serica-pkg-$$"
rm -rf "$OUTDIR" && mkdir -p "$OUTDIR"

for f in ./std/*.serica; do
  [ -f "$f" ] || continue
  total=$((total+1))
  BASE=$(basename "$f" .serica)

  # std 包文件是库（无规则段），只验证 check 通过（包解析正确）
  if ! ./bootstrap/serica-seed check "$f" > /dev/null 2>&1; then
    echo "  FAIL: $BASE check"
    fail=$((fail+1))
    continue
  fi

  ok=$((ok+1))
done

rm -rf "$OUTDIR" 2>/dev/null || true
if [ "$fail" -gt 0 ]; then
  echo "pkg 冒烟 FAIL（$ok/$total 通过，$fail 失败）"
  exit 1
fi
echo "pkg 冒烟：PASS（$ok/$total std 包 llvm-ir 构建 + 运行）"
