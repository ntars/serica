#!/bin/bash
cd "$(dirname "$0")/../.."
[ -x ./serica ] || (cd archive/seed && go build -o ../../serica .) 2>/dev/null
./serica build tests/参数/profile_bare_拒绝.serica --profile bare -o /tmp/bare_out 2>/dev/null
rc=$?
exp=$(cat tests/参数/profile_bare_拒绝.exit)
if [ "$rc" = "$exp" ]; then
  echo "bare profile 断言 PASS（rc=$rc）"
  rm -f /tmp/bare_out
  exit 0
else
  echo "bare profile 断言 FAIL（rc=$rc exp=$exp）"
  exit 1
fi
