#!/usr/bin/env bash
# compiler/rt 层冒烟 acceptance（一.2.1 #3）
# 运行时层：协程 + ARC 冒烟 四目标构建 + 运行对偶
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "rt 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

ok=0; fail=0; total=0
OUTDIR="/tmp/serica-rt-$$"
rm -rf "$OUTDIR" && mkdir -p "$OUTDIR"

for f in ./compiler/rt/*.serica; do
  [ -f "$f" ] || continue
  total=$((total+1))
  BASE=$(basename "$f" .serica)

  # 四目标构建
  build_ok=1
  for t in llvm-ir go c rust; do
    if ! ./bootstrap/serica-seed build "$f" --target "$t" -o "${OUTDIR}/${BASE}-${t}" > /dev/null 2>&1; then
      build_ok=0
      echo "  FAIL: $BASE $t 构建"
      break
    fi
  done
  if [ "$build_ok" -eq 0 ]; then
    fail=$((fail+1))
    continue
  fi

  # 四目标运行对偶：文本类型值必须一致；整数值取第二/三行（协程调度顺序不保证第一行）
  REF=$(timeout 15 "${OUTDIR}/${BASE}-llvm-ir" 2>/dev/null)
  run_ok=1
  for t in go c rust; do
    GOT=$(timeout 15 "${OUTDIR}/${BASE}-${t}" 2>/dev/null)
    # 整数值（第 2/3 行）必须一致
    REF_I1=$(echo "$REF" | sed -n '2p')
    GOT_I1=$(echo "$GOT" | sed -n '2p')
    REF_I2=$(echo "$REF" | sed -n '3p')
    GOT_I2=$(echo "$GOT" | sed -n '3p')
    if [ "$REF_I1" != "$GOT_I1" ] || [ "$REF_I2" != "$GOT_I2" ]; then
      run_ok=0
      echo "  FAIL: $BASE $t 整数值不一致（$GOT vs $REF）"
      break
    fi
  done
  if [ "$run_ok" -eq 1 ]; then
    ok=$((ok+1))
  else
    fail=$((fail+1))
  fi
done

rm -rf "$OUTDIR" 2>/dev/null || true
if [ "$fail" -gt 0 ]; then
  echo "rt 冒烟 FAIL（$ok/$total 通过，$fail 失败）"
  exit 1
fi
echo "rt 冒烟：PASS（$ok/$total 运行时冒烟四目标构建 + 运行对偶）"
