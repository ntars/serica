#!/usr/bin/env bash
# SC-05 ratchet: skip_missing_rules (files with 函数/通用 but no 规则 section whose
# build fails) only decreases.
#
# Usage:
#   bash scripts/acceptance/sc05_ratchet.sh            # assert current <= recorded
#   bash scripts/acceptance/sc05_ratchet.sh --set N   # lower the recorded value to N
# Record: scripts/acceptance/sc05_ratchet.json ({"skip_missing_rules": N})
# Exit: 0 = current <= recorded; 1 = current > recorded (regression, forbidden).
set -u
cd "$(dirname "$0")/../.." || exit 2
REC=scripts/acceptance/sc05_ratchet.json
[ -f "$REC" ] || { echo "sc05 ratchet: missing $REC"; exit 1; }

OUT=$(mktemp /tmp/serica-sc05-ratchet.XXXXXX)
trap 'rm -f "$OUT"' EXIT
./serica selfhost --verify > "$OUT" 2>&1
cur=$(head -1 "$OUT" | python3 -c '
import re, sys
s = sys.stdin.buffer.read().decode("utf-8", "replace")
m = re.search(r"\u8df3\u8fc7\uff08\u7f3a\u89c4\u5219\uff09" + r"(\d+)", s)
print(m.group(1) if m else "")
')
case "$cur" in
  ''|*[!0-9]*) echo "sc05 ratchet: cannot parse current missing count: $(head -1 "$OUT")"; exit 1 ;;
esac
rec=$(python3 -c "import json;print(json.load(open('$REC'))['skip_missing_rules'])")

case "${1:-}" in
  --set)
    n=${2:?--set N}
    python3 - "$REC" "$n" "$cur" <<'PY'
import json, sys
p, new, cur = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
d = json.load(open(p, encoding='utf-8'))
assert new <= cur, f"ratchet only decreases: --set {new} > current {cur}"
d['skip_missing_rules'] = new
json.dump(d, open(p, 'w', encoding='utf-8'), ensure_ascii=False)
open(p, 'a', encoding='utf-8').write('\n')
PY
    echo "sc05 ratchet: recorded $rec -> $n (current $cur)"
    exit 0
    ;;
esac

if [ "$cur" -gt "$rec" ]; then
  echo "sc05 ratchet: FAIL — missing=$cur > recorded $rec (ratchet: only decreases)"
  exit 1
fi
echo "sc05 ratchet: OK — missing=$cur <= recorded $rec"
exit 0
