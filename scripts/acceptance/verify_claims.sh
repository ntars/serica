#!/bin/bash
# SC-07 门禁断言：final-goal 的输出声明必须与严格口径实测 + docs/metrics.json 一致。
# 用法：
#   bash scripts/acceptance/verify_claims.sh --claims-file <file>   # 形如 PASS|判据3/4 严格口径 / FINAL|all_pass
#   bash scripts/acceptance/verify_claims.sh --transcript <file>    # final-goal 输出转录
# 规则：只要声明「判据3/4 … PASS」或「最终目标：全部 PASS」，而严格口径实测或 metrics 为 FAIL，
#       立即 exit 1 并打印「门禁断言 FAIL」；claims 缺少判据3/4 记录也 FAIL（防删行绕过）。
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 2

CLAIMS=""
TRANS=""
while [ $# -gt 0 ]; do
  case "$1" in
    --claims-file) CLAIMS="${2:-}"; shift 2 ;;
    --transcript) TRANS="${2:-}"; shift 2 ;;
    *) echo "用法: verify_claims.sh --claims-file <file> | --transcript <file>"; exit 2 ;;
  esac
done
if [ -z "$CLAIMS" ] && [ -z "$TRANS" ]; then
  echo "用法: verify_claims.sh --claims-file <file> | --transcript <file>"
  exit 2
fi

actual34=FAIL
if bash scripts/acceptance/criteria34_strict.sh >/tmp/verify_claims_criteria34.$$ 2>&1; then
  actual34=PASS
fi
rm -f /tmp/verify_claims_criteria34.$$

metrics34=$(python3 - <<'PY'
import json
try:
    m = json.load(open('docs/metrics.json', encoding='utf-8'))
    print(m.get('criteria_3_4', ''))
except Exception:
    print('')
PY
)
metrics_final=$(python3 - <<'PY'
import json
try:
    m = json.load(open('docs/metrics.json', encoding='utf-8'))
    print(m.get('final_goal', ''))
except Exception:
    print('')
PY
)

claim34=""
claim_final=""
if [ -n "$CLAIMS" ]; then
  [ -f "$CLAIMS" ] || { echo "[FAIL] claims 文件不存在：${CLAIMS}"; exit 1; }
  claim34=$(awk -F'|' '$2 ~ /^判据3\/4/ {v=$1} END{print v}' "$CLAIMS")
  fin=$(awk -F'|' '$1=="FINAL" {v=$2} END{print v}' "$CLAIMS")
  [ "$fin" = "all_pass" ] && claim_final=PASS
  [ "$fin" = "not_pass" ] && claim_final=FAIL
fi
if [ -n "$TRANS" ]; then
  [ -f "$TRANS" ] || { echo "[FAIL] transcript 文件不存在：${TRANS}"; exit 1; }
  if grep -qE '^-> 判据3/4.*PASS' "$TRANS"; then claim34=PASS; fi
  if grep -qE '^-> 判据3/4.*FAIL' "$TRANS"; then claim34=FAIL; fi
  if grep -qE '^最终目标：全部 PASS' "$TRANS"; then claim_final=PASS; fi
  if grep -qE '^最终目标：不成立' "$TRANS"; then claim_final=FAIL; fi
fi

fail=0
if [ -z "$claim34" ]; then
  echo "[FAIL] 门禁断言：找不到判据3/4 结果记录（输出行缺失/被绕过）"
  fail=1
fi
if [ "$claim34" = "PASS" ] && { [ "$actual34" != "PASS" ] || [ "$metrics34" != "PASS" ]; }; then
  echo "[FAIL] 门禁断言：final-goal 判据3/4 行宣称 PASS，但严格口径实测=${actual34}、metrics criteria_3_4=${metrics34}"
  fail=1
fi
if [ "$claim34" = "FAIL" ] && [ "$actual34" = "PASS" ] && [ "$metrics34" = "PASS" ]; then
  echo "[FAIL] 门禁断言：final-goal 判据3/4 记 FAIL，但严格口径实测/metrics 已 PASS"
  fail=1
fi
if [ "$claim_final" = "PASS" ] && { [ "$actual34" != "PASS" ] || [ "$metrics_final" != "PASS" ]; }; then
  echo "[FAIL] 门禁断言：final-goal 宣称最终目标全部 PASS，但严格口径=${actual34}、metrics final_goal=${metrics_final}"
  fail=1
fi
if [ "$claim_final" = "FAIL" ] && [ "$metrics_final" = "PASS" ]; then
  echo "[FAIL] 门禁断言：final-goal 记 FAIL，但 metrics final_goal=${metrics_final}"
  fail=1
fi
if [ "$metrics34" != "$actual34" ]; then
  echo "[FAIL] 门禁断言：docs/metrics.json criteria_3_4=${metrics34} 与严格口径实测=${actual34} 不一致"
  fail=1
fi

if [ "$fail" -eq 0 ]; then
  echo "verify_claims: PASS（claims 与严格口径/metrics 一致：判据3/4=${claim34}/${actual34}，metrics=${metrics34}，final=${claim_final:-未声明}/${metrics_final}）"
  exit 0
fi
echo "verify_claims: FAIL（门禁断言未通过，拒绝与严格口径/metrics 矛盾的 PASS 声明）"
exit 1
