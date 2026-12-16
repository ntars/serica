#!/usr/bin/env bash
# compiler/lower 层冒烟 acceptance（一.2.1 #3）
# AST→SIR 降级层：bootstrap 对 tests/端到端/ 全量构建四目标 + 运行对偶
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "lower 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

ok=0; fail=0; total=0
OUTDIR="/tmp/serica-lower-$$"
rm -rf "$OUTDIR" && mkdir -p "$OUTDIR"

for f in ./tests/端到端/*.serica; do
  [ -f "$f" ] || continue
  [ -f "${f%.serica}.expected" ] || continue
  total=$((total+1))

  build_ok=1
  for t in llvm-ir go c rust; do
    if ! ./bootstrap/serica-seed build "$f" --target "$t" -o "${OUTDIR}/${t}" > /dev/null 2>&1; then
      build_ok=0
      echo "  FAIL: $(basename "$f") $t 构建"
      break
    fi
  done
  if [ "$build_ok" -eq 0 ]; then
    fail=$((fail+1))
    continue
  fi

  REF=$("${OUTDIR}/llvm-ir" 2>/dev/null)
  EXPECTED=$(cat "${f%.serica}.expected")
  if [ "$REF" != "$EXPECTED" ]; then
    fail=$((fail+1))
    echo "  FAIL: $(basename "$f") llvm-ir 输出与 expected 不一致"
    continue
  fi

  run_ok=1
  for t in go c rust; do
    GOT=$("${OUTDIR}/${t}" 2>/dev/null)
    if [ "$GOT" != "$REF" ]; then
      run_ok=0
      echo "  FAIL: $(basename "$f") $t 与 llvm-ir 不一致"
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
  echo "lower 冒烟 FAIL（$ok/$total 通过，$fail 失败）"
  exit 1
fi
echo "lower 冒烟：PASS（$ok/$total 端到端四目标构建 + 运行对偶 + expected 匹配）"
