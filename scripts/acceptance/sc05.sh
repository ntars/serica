#!/usr/bin/env bash
# SC-05 gate (criteria 3/4 strictification, SC-05 card 2+3): classify all compiler/ files.
#
# Counts (same as archive/seed/cmd_selfhost.go):
#   pass          - files whose 词法/语法/名字/类型/语义 all pass (no E-code):
#                   pure data + library-style modules + files with a 规则 section
#   skip(data)    - no 函数/通用 container sections: pure data/const/type declarations
#   skip(lib)     - has functions, no 输出 section, no 规则 section: library module
#   skip(missing) - has 函数/通用, no 规则 section AND build fails: counted FAIL
#   fail          - real check/build failures + skip(missing)
#
# Target (card 3): skip(missing) = 0 and fail = 0 and pass >= min(550, total).
# (550 is the SC-08-era baseline; current measured 551 = 667 - 116 lib files.)
# Exit: 0 = achieved; 1 = not achieved.
set -u
cd "$(dirname "$0")/../.." || exit 2

OUT=$(mktemp /tmp/serica-sc05.XXXXXX)
trap 'rm -f "$OUT" "$OUT.parse"' EXIT
./serica selfhost --verify > "$OUT" 2>&1
line=$(head -1 "$OUT")
grep -E 'selfhost:' "$OUT" | tail -3 | sed 's/^/selfhost: /'

# parse the count line with python. The regex is built from \u escapes (pure ASCII
# heredoc body; the input line is piped in byte-exact, so the CJK matches).
printf '%s' "$line" | SC05_PARSE="$OUT.parse" python3 - <<PYEOF
import os, re, sys
s = sys.stdin.buffer.read().decode("utf-8", "replace")
pat = (r"selfhost: (-?\d+)" + "\u901a\u8fc7" + " / "
       + "\u8df3\u8fc7\uff08\u6570\u636e\uff09" + r"(\d+)" + " / "
       + "\u8df3\u8fc7\uff08\u5e93\uff09" + r"(\d+)" + " / "
       + "\u8df3\u8fc7\uff08\u7f3a\u89c4\u5219\uff09" + r"(\d+)"
       + " / (" + r"\d+)" + " " + "\u5931\u8d25" + "\uff0c" + "\u5171 "
       + r"(\d+)" + " " + "\u4e2a\u6587\u4ef6")
m = re.search(pat, s)
vals = list(m.groups()) if m else ["0"] * 6
open(os.environ["SC05_PARSE"], "w").write("\n".join(vals) + "\n")
PYEOF
pass=$(sed -n 1p "$OUT.parse" 2>/dev/null); pass=${pass:-0}
skip_data=$(sed -n 2p "$OUT.parse" 2>/dev/null); skip_data=${skip_data:-0}
skip_lib=$(sed -n 3p "$OUT.parse" 2>/dev/null); skip_lib=${skip_lib:-0}
skip_missing=$(sed -n 4p "$OUT.parse" 2>/dev/null); skip_missing=${skip_missing:-0}
fail=$(sed -n 5p "$OUT.parse" 2>/dev/null); fail=${fail:-0}
total=$(sed -n 6p "$OUT.parse" 2>/dev/null); total=${total:-0}
rm -f "$OUT.parse"
if [ "$total" -eq 0 ] && [ "$pass" -eq 0 ]; then
  # fallback: position-based numeric extraction (no CJK in the regex at all)
  pass=$(head -1 "$OUT" | python3 -c 'import re,sys; s=sys.stdin.buffer.read().decode("utf-8","replace"); m=re.search(r"selfhost: (-?\d+)",s); print(m.group(1) if m else "0")')
  total=$(head -1 "$OUT" | python3 -c 'import re,sys; s=sys.stdin.buffer.read().decode("utf-8","replace"); n=re.findall(r"-?\d+",s); print(n[-1] if n else "0")')
  skip_data=$(head -1 "$OUT" | python3 -c 'import re,sys; s=sys.stdin.buffer.read().decode("utf-8","replace"); m=re.findall(r"(\d+)",s); print(m[1] if len(m)>1 else "0")')
  skip_lib=$(head -1 "$OUT" | python3 -c 'import re,sys; s=sys.stdin.buffer.read().decode("utf-8","replace"); m=re.findall(r"(\d+)",s); print(m[2] if len(m)>2 else "0")')
  skip_missing=$(head -1 "$OUT" | python3 -c 'import re,sys; s=sys.stdin.buffer.read().decode("utf-8","replace"); m=re.findall(r"(\d+)",s); print(m[3] if len(m)>3 else "0")')
  fail=$(head -1 "$OUT" | python3 -c 'import re,sys; s=sys.stdin.buffer.read().decode("utf-8","replace"); m=re.findall(r"(\d+)",s); print(m[4] if len(m)>4 else "0")')
fi
if [ "$total" -eq 0 ] && [ "$pass" -eq 0 ]; then
  echo "sc05: cannot parse count line: $line"; exit 1
fi
if [ "$total" -eq 0 ] && [ "$pass" -eq 0 ]; then
  echo "sc05: cannot parse count line: $line"; exit 1
fi

# arithmetic: 通过 + 库 + 缺规则 + 真实失败 = 总数 (数据 is included in 通过)
real_fail=$((fail - skip_missing))
sum=$((pass + skip_lib + skip_missing + real_fail))
if [ "$sum" != "$total" ]; then
  echo "sc05: arithmetic mismatch (sum=$sum total=$total)"; exit 1
fi

# ratchet: missing rules only decreases
if bash scripts/acceptance/sc05_ratchet.sh; then :; else exit 1; fi

bad=0
if [ "$skip_missing" -ne 0 ]; then
  echo "sc05: skip_missing=$skip_missing (target 0; add a 规则： section after 函数：/通用：)"
  bad=1
fi
if [ "$real_fail" -ne 0 ]; then
  echo "sc05: real_fail=$real_fail (must be 0)"
  bad=1
fi
threshold=550
if [ "$total" -lt "$threshold" ]; then
  threshold=$total
fi
if [ "$pass" -lt "$threshold" ]; then
  echo "sc05: pass below threshold (pass=$pass, threshold=$threshold)"
  bad=1
fi
if [ $bad -eq 0 ]; then
  echo "sc05: OK — pass=$pass data=$skip_data lib=$skip_lib missing=$skip_missing fail=$fail total=$total"
fi
exit $bad
