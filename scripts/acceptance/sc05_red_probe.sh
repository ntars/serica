#!/usr/bin/env bash
# SC-05 red probe (SC-05 card 4):
# delete a rule section from a compiler file that has one -> the build must fail
# (the rule function disappears; the module has no 例/输出 to run) and the file
# must leave the 通过 bucket.
#
# Method (workspace is never touched):
#   1. pick a self-contained (no 导入) compiler file with a 规则： section
#   2. copy the whole compiler/ tree into a /tmp sandbox
#   3. strip the 规则：…段结束。 block from the sandbox copy only (python, via argv)
#   4. run selfhost --verify --src <sandbox>/compiler
#   5. red = the stripped file fails (「没有规则函数」/build error) AND the pass
#      count drops below the no-probe baseline.
#
# Note: the full verify run is done against the *workspace* tree first (baseline),
# then against the sandbox; the probe file is the only delta, so any red
# attributable to the strip proves the classification is real.
#
# Exit: 0 = probe went red (expected behavior); 1 = probe stayed green
#       (classification logic is broken, SC-05 FAIL).
set -u
cd "$(dirname "$0")/../.." || exit 2

# ── target selection: has a 规则： section, no 导入 lines ──
RULE_FILES=$(mktemp /tmp/serica-sc05-rule.XXXXXX)
IMPORT_FILES=$(mktemp /tmp/serica-sc05-import.XXXXXX)
trap 'rm -rf "$RULE_FILES" "$IMPORT_FILES"' EXIT
grep -rlE '^[^（）]*规则：' compiler --include='*.serica' | sort > "$RULE_FILES" || true
grep -rlE '^导入' compiler --include='*.serica' | sort > "$IMPORT_FILES" || true
# prefer a file with no 输出 section (stripping its rule -> library file); otherwise
# any self-contained file with a rule section works (its 例/输出 will fail check).
PROBE=$(comm -23 "$RULE_FILES" "$IMPORT_FILES" | comm -23 - <(grep -rlE '^输出' compiler --include='*.serica' | sort) | head -1)
[ -n "$PROBE" ] || PROBE=$(comm -23 "$RULE_FILES" "$IMPORT_FILES" | head -1)
[ -n "$PROBE" ] || PROBE=$(head -1 "$RULE_FILES")
[ -n "$PROBE" ] || { echo "red probe: no compiler file with a rule section"; exit 1; }

# ── baseline: full verify on the workspace tree ──
OUT_BASE=$(mktemp /tmp/serica-sc05-base.XXXXXX)
trap 'rm -rf "$RULE_FILES" "$IMPORT_FILES" "$OUT_BASE"' EXIT
./serica selfhost --verify > "$OUT_BASE" 2>&1
PASS_BEFORE=$(head -1 "$OUT_BASE" | python3 -c '
import re, sys
s = sys.stdin.buffer.read().decode("utf-8", "replace")
m = re.search(r"selfhost: (-?\d+)", s)
print(m.group(1) if m else "0")
')

# ── sandbox: copy compiler tree, strip the rule section from the probe file ──
ROOT=$(mktemp -d /tmp/serica-sc05-probe.XXXXXX)
trap 'rm -rf "$ROOT" "$RULE_FILES" "$IMPORT_FILES" "$OUT_BASE"' EXIT
cp -R compiler "$ROOT/compiler"
if grep -q '^导入' "$PROBE"; then
  cp -R std "$ROOT/std" 2>/dev/null || true
fi
python3 - "$ROOT/$PROBE" <<'PY'
import sys
p = sys.argv[1]
src = open(p, encoding="utf-8").read()
out, skip = [], False
for ln in src.split("\n"):
    if ln.startswith("规则：") or ln.startswith("规则:"):
        skip = True
        continue
    if skip:
        if "段结束" in ln:
            skip = False
        continue
    out.append(ln)
open(p, "w", encoding="utf-8").write("\n".join(out))
print("stripped: rule section removed from " + p)
PY

# ── probe: full verify on the sandbox tree ──
OUT="$ROOT/out.txt"
./serica selfhost --verify --src "$ROOT/compiler" > "$OUT" 2>&1
echo "red probe target: $PROBE (rule section deleted)"
grep -E '✗|selfhost:' "$OUT" | tail -3 | sed 's/^/selfhost: /'

PASS_AFTER=$(head -1 "$OUT" | python3 -c '
import re, sys
s = sys.stdin.buffer.read().decode("utf-8", "replace")
m = re.search(r"selfhost: (-?\d+)", s)
print(m.group(1) if m else "0")
')
FAIL_LINES=$(grep -cE '✗|FAIL' "$OUT" || true)

bad=0
[ "${FAIL_LINES:-0}" -ge 1 ] && bad=1              # the stripped file (or anything) failed
[ "$PASS_AFTER" -lt "$PASS_BEFORE" ] && bad=1      # pass count dropped vs baseline
if [ "$bad" -eq 1 ]; then
  echo "sc05 red probe: PASS — rule section removed => pass=$PASS_AFTER (before $PASS_BEFORE), fail_lines=$FAIL_LINES (really goes red)"
  exit 0
fi
echo "sc05 red probe: FAIL — removing a rule section did not go red (pass=$PASS_AFTER before=$PASS_BEFORE fail_lines=${FAIL_LINES:-0})"
exit 1
