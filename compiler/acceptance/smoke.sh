#!/bin/bash
# compiler/ 各层 acceptance 汇总（一.2.1 #3）
set -e
cd "$(dirname "$0")/../.."
ok=0; fail=0
for s in compiler/acceptance/*.sh; do
  [ "$(basename "$s")" = "smoke.sh" ] && continue
  if bash "$s" > /dev/null 2>&1; then
    ok=$((ok+1))
  else
    echo "FAIL: $s"
    fail=$((fail+1))
  fi
done
echo "compiler 各层冒烟：$ok 通过 / $fail 失败"
[ "$fail" -eq 0 ] || exit 1
