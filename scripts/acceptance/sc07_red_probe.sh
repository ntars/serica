#!/bin/bash
# SC-07 红探针（待做清单 §2.20 SC-07 ④）：
#   A：伪造 final-goal 转录把判据 3/4 行改回 PASS（并宣称最终目标全部 PASS）→ verify_claims 必须 FAIL。
#   B：伪造 claims 文件把判据 3/4 记 PASS → verify_claims 必须 FAIL。
#   C（对照）：当前真实状态（判据3/4 FAIL、最终目标 FAIL）的 claims → verify_claims PASS。
# 不修改仓库文件；全部临时文件在 mktemp 目录。期望成立时 exit 0。
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 2

tmp=$(mktemp -d /tmp/serica-sc07-red.XXXXXX)
trap 'rm -rf "$tmp"' EXIT
fail=0

echo "== 探针 A：把 final-goal 输出里的判据 3/4 行改回 PASS → 门禁断言必须 FAIL =="
cat > "$tmp/fake_transcript.log" <<'EOF'
== 独立完整判定 (I1–I4) ==
-> 独立完整判定 PASS
== 判据3/4 自研零桩 ==
-> 判据3/4 自研零桩 PASS
最终目标：全部 PASS
EOF
bash scripts/acceptance/verify_claims.sh --transcript "$tmp/fake_transcript.log" > "$tmp/a.log" 2>&1
arc=$?
sed 's/^/    /' "$tmp/a.log"
if [ "$arc" -ne 0 ] && grep -q '门禁断言' "$tmp/a.log"; then
  echo "  [红探针 A 符合预期] 判据3/4 假 PASS 被 verify_claims 打红（rc=${arc}）"
else
  echo "  [红探针 A 不符合预期] 期望 verify_claims 非 0 且含「门禁断言」，实得 rc=${arc}"
  fail=1
fi

echo "== 探针 B：claims 文件把判据 3/4 记 PASS（FINAL all_pass）→ 门禁断言必须 FAIL =="
cat > "$tmp/fake.claims" <<'EOF'
FAIL|判据12 规格完整
PASS|判据3/4 严格口径
FINAL|all_pass
EOF
bash scripts/acceptance/verify_claims.sh --claims-file "$tmp/fake.claims" > "$tmp/b.log" 2>&1
brc=$?
sed 's/^/    /' "$tmp/b.log"
if [ "$brc" -ne 0 ] && grep -q '门禁断言' "$tmp/b.log"; then
  echo "  [红探针 B 符合预期] claims 假 PASS 被 verify_claims 打红（rc=${brc}）"
else
  echo "  [红探针 B 不符合预期] 期望 verify_claims 非 0 且含「门禁断言」，实得 rc=${brc}"
  fail=1
fi

echo "== 探针 C（对照）：当前真实严格口径 FAIL 的 claims → verify_claims PASS =="
cat > "$tmp/real.claims" <<'EOF'
FAIL|判据12 规格完整
FAIL|判据3/4 严格口径
FINAL|not_pass
EOF
bash scripts/acceptance/verify_claims.sh --claims-file "$tmp/real.claims" > "$tmp/c.log" 2>&1
crc=$?
sed 's/^/    /' "$tmp/c.log"
if [ "$crc" -eq 0 ]; then
  echo "  [对照 C 符合预期] 诚实 FAIL claims 与实测/metrics 一致（rc=0）"
else
  echo "  [对照 C 不符合预期] 期望 verify_claims rc=0，实得 rc=${crc}"
  fail=1
fi

echo ""
if [ "$fail" -eq 0 ]; then
  echo "sc07_red_probe: PASS（红探针 A/B 真打红，诚实对照 C 通过）"
  exit 0
fi
echo "sc07_red_probe: FAIL"
exit 1
