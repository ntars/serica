#!/usr/bin/env bash
# compiler/smir 层冒烟 acceptance（一.2.1 #3）
# 机器 IR 层：LLVM IR 构建 + 运行 + 反汇编核对
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "smir 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

ok=0; fail=0; total=0
OUTDIR="/tmp/serica-smir-$$"
rm -rf "$OUTDIR" && mkdir -p "$OUTDIR"

for f in ./tests/端到端/中间层抛出.serica ./tests/端到端/例段带注释.serica; do
  [ -f "$f" ] || continue
  total=$((total+1))
  BASE=$(basename "$f" .serica)

  # 构建 LLVM IR 目标
  if ! ./bootstrap/serica-seed build "$f" --target llvm-ir -o "${OUTDIR}/${BASE}" > /dev/null 2>&1; then
    echo "  FAIL: $BASE llvm-ir 构建"
    fail=$((fail+1))
    continue
  fi

  # 运行
  if ! timeout 10 "${OUTDIR}/${BASE}" > /dev/null 2>&1; then
    echo "  FAIL: $BASE 运行"
    fail=$((fail+1))
    continue
  fi

  # 反汇编核对：生成的二进制包含 rule 函数
  if command -v nm > /dev/null 2>&1; then
    if ! nm "${OUTDIR}/${BASE}" 2>/dev/null | grep -q "rule"; then
      echo "  FAIL: $BASE 反汇编无 rule 函数"
      fail=$((fail+1))
      continue
    fi
  fi

  ok=$((ok+1))
done

rm -rf "$OUTDIR" 2>/dev/null || true
if [ "$fail" -gt 0 ]; then
  echo "smir 冒烟 FAIL（$ok/$total 通过，$fail 失败）"
  exit 1
fi
echo "smir 冒烟：PASS（$ok/$total LLVM IR 构建 + 运行 + 反汇编核对）"
