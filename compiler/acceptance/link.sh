#!/usr/bin/env bash
# compiler/link 层冒烟 acceptance（一.2.1 #3）
# 链接器层：多文件构建 + 符号解析 + 运行对偶
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "link 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

ok=0; fail=0; total=0
OUTDIR="/tmp/serica-link-$$"
rm -rf "$OUTDIR" && mkdir -p "$OUTDIR"

# 跨篇测试：多篇导入
for f in ./tests/跨篇/*.serica; do
  [ -f "$f" ] || continue
  # 跳过负例（导入不存在的篇）和纯库文件（无规则段）
  case "$f" in *导入不存在*|*环*|*工具*) continue;; esac
  total=$((total+1))
  BASE=$(basename "$f" .serica)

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

  REF=$(timeout 10 "${OUTDIR}/${BASE}-llvm-ir" 2>/dev/null)
  run_ok=1
  for t in go c rust; do
    GOT=$(timeout 10 "${OUTDIR}/${BASE}-${t}" 2>/dev/null)
    if [ "$GOT" != "$REF" ]; then
      run_ok=0
      echo "  FAIL: $BASE $t 与 llvm-ir 不一致"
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
  echo "link 冒烟 FAIL（$ok/$total 通过，$fail 失败）"
  exit 1
fi
echo "link 冒烟：PASS（$ok/$total 跨篇四目标构建 + 运行对偶）"
