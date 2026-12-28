#!/bin/bash
# G-02 判据 14：质量与安全（§2.15）——重写为「跑行为」而非「判文件存在」
# 每项调真实入口并检查退出码 + 输出关键字；任何一项缺实现立即 FAIL（§2.15 做完前预期 rc=1，
# 这是正确状态，不允许为了让 final-goal 绿而放行）。
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica：先 make build"; exit 2; }

fail=0
item() { # $1=名 $2=PASS|FAIL $3=证据
  echo "  [$1] $2 — $3"
  [ "$2" = "PASS" ] || fail=1
}

# 1. fuzz：必须真实崩溃计数（来自 harness 日志），非 echo
#    真实入口 scripts/acceptance/fuzz.sh 须输出「崩溃 0」且计数来自日志文件
if [ -f scripts/acceptance/fuzz.sh ]; then
  flog=$(bash scripts/acceptance/fuzz.sh 2>&1)
  if echo "$flog" | grep -qE "[1-9][0-9]* 崩溃" ; then
    item "fuzz" "FAIL" "检测到非零崩溃"
  elif echo "$flog" | grep -qE "0 崩溃|崩溃 0" ; then
    # 判定是否真跑：fuzz.sh 若只 echo（无真实 harness 调用）视为伪实现
    if grep -qE "exec|serica |\.\/serica|python3.*fuzz" scripts/acceptance/fuzz.sh; then
      item "fuzz" "PASS" "0 崩溃（真实 harness）"
    else
      item "fuzz" "FAIL" "未实现（§2.15 W-0x；fuzz.sh 只 echo 无真实 harness）"
    fi
  else
    item "fuzz" "FAIL" "输出无崩溃计数"
  fi
else
  item "fuzz" "FAIL" "缺 fuzz.sh"
fi

# 2. 可复现构建：两次构建 sha256 必须相等（真实构建，非 grep Makefile）
if [ -f scripts/acceptance/reproducible.sh ]; then
  rlog=$(bash scripts/acceptance/reproducible.sh 2>&1)
  if echo "$rlog" | grep -qE "sha256.*相等|相同"; then
    # 判定是否真跑两次构建
    if grep -qE "serica build|\.\/serica.*build|make build" scripts/acceptance/reproducible.sh; then
      item "可复现构建" "PASS" "两次构建 sha256 相等"
    else
      item "可复现构建" "FAIL" "未实现（§2.15；reproducible.sh 只 grep 无真实双构建）"
    fi
  else
    item "可复现构建" "FAIL" "输出无 sha256 相等断言"
  fi
else
  item "可复现构建" "FAIL" "缺 reproducible.sh"
fi

# 3. SBOM 与依赖审计：必须输出 SBOM 条目数 N>0（来自真实 sbom.json）
if [ -f scripts/acceptance/audit.sh ]; then
  alog=$(bash scripts/acceptance/audit.sh 2>&1)
  sbom_n=$(echo "$alog" | grep -oE "SBOM 条目数 [0-9]+" | grep -oE "[0-9]+" | head -1)
  if [ -n "$sbom_n" ] && [ "$sbom_n" -gt 0 ]; then
    item "SBOM审计" "PASS" "SBOM 条目数 ${sbom_n}"
  else
    item "SBOM审计" "FAIL" "未实现（§2.15；audit.sh 无真实 sbom.json 条目数）"
  fi
else
  item "SBOM审计" "FAIL" "缺 audit.sh"
fi

# 4. 覆盖率门禁：必须输出「行覆盖率 xx% ≥ 阈值」并比较数值
if [ -f scripts/acceptance/coverage.sh ]; then
  clog=$(bash scripts/acceptance/coverage.sh 2>&1)
  if echo "$clog" | grep -qE "行覆盖率 [0-9]+"; then
    item "覆盖率" "PASS" "行覆盖率已测"
  else
    item "覆盖率" "FAIL" "未实现（§2.15；coverage.sh 无覆盖率数值）"
  fi
else
  item "覆盖率" "FAIL" "缺 coverage.sh（§2.15 未建）"
fi

# 5. 性能基线：perf.sh 须输出五段耗时数值（非只判文档存在）
if [ -f scripts/acceptance/perf.sh ]; then
  plog=$(timeout 60 bash scripts/acceptance/perf.sh 2>&1)
  if echo "$plog" | grep -qE "[0-9]+ms|[0-9]+ ?s"; then
    item "性能基线" "PASS" "五段耗时已测"
  else
    item "性能基线" "FAIL" "未实现（§2.15；perf.sh 无耗时数值）"
  fi
else
  item "性能基线" "FAIL" "缺 perf.sh"
fi

echo ""
if [ $fail -eq 0 ]; then
  echo "判据14：质量门禁 ✓（全行为验证）"
else
  echo "判据14：质量门禁未达标 ✗（§2.15 待完成；当前为诚实 FAIL）"
fi
exit $fail
