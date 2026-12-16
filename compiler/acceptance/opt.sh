#!/usr/bin/env bash
# compiler/opt 层冒烟 acceptance（一.2.1 #3）
# 优化层：常量折叠 + 死码消除冒烟（四目标构建 + 运行对偶）
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "opt 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

ok=0; fail=0; total=0
OUTDIR="/tmp/serica-opt-$$"
rm -rf "$OUTDIR" && mkdir -p "$OUTDIR"

# 常量折叠：整数运算
cat > "${OUTDIR}/const_fold.serica" << 'EOF'
《常量折叠》

设定：甲〈整数〉、乙〈整数〉、丙〈整数〉。

规则：
甲记为2加上3。
乙记为甲乘以4。
丙记为乙加上5。
段结束。

输出：甲、乙、丙。
EOF

# 死码：条件分支
cat > "${OUTDIR}/dead_code.serica" << 'EOF'
《死码》

设定：甲〈整数〉、乙〈整数〉。

规则：
甲记为1。
如果甲等于1，乙记为2；否则，乙记为3。
段结束。

输出：甲、乙。
EOF

for f in "${OUTDIR}"/*.serica; do
  [ -f "$f" ] || continue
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
  echo "opt 冒烟 FAIL（$ok/$total 通过，$fail 失败）"
  exit 1
fi
echo "opt 冒烟：PASS（$ok/$total 优化冒烟四目标构建 + 运行对偶）"
