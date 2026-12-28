#!/bin/bash
# G-05 伪实现检测（待做清单 §2.0）：
# 给一个 acceptance 脚本名，检测其是否「伪实现」（只 echo PASS / 只 [ -f ] / 无真实退出码判定）。
# 用法：bash no_fake.sh <脚本名>
# 退出码：0=真实实现(可信任)；1=伪实现(拦截)；2=文件不存在
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2

name="${1:-}"
[ -n "$name" ] || { echo "用法: no_fake.sh <脚本名>"; exit 2; }
f="scripts/acceptance/$name"
[ -f "$f" ] || { echo "$name: 不存在"; exit 2; }

src=$(cat "$f")
lines=$(wc -l < "$f" | tr -d ' ')

# 伪实现特征：
# 1. 只 echo PASS/OK 无任何真实命令调用（无 ./serica / bash / go / python 等真实入口）
has_real_cmd=$(echo "$src" | grep -vE '^\s*#' | grep -cE '\./serica |go run |go test |bash scripts/|python3 scripts/|\.\./seed|/seed ' | head -1); [ -z "$has_real_cmd" ] && has_real_cmd=0
echo_count=$(echo "$src" | grep -cE 'echo .*(PASS|OK|✓|通过)' | head -1); [ -z "$echo_count" ] && echo_count=0
file_check=$(echo "$src" | grep -cE '\[ -f |\[ -d |test -f|test -d' | head -1); [ -z "$file_check" ] && file_check=0
exit_code_check=$(echo "$src" | grep -cE 'exit [01]|\$?|rc=' | head -1); [ -z "$exit_code_check" ] && exit_code_check=0

# 内容扫描识别: grep 实际文件内容做检查(非只判文件存在/行数) + 有退出码判定 → 真实实现
content_scan=$(printf '%s' "$src" | grep -vE '^[[:space:]]*#' | grep -cE 'grep ' | head -1); [ -z "$content_scan" ] && content_scan=0
reads_files=$(printf '%s' "$src" | grep -vE '^[[:space:]]*#' | grep -cE 'cat |grep |head |sed ' | head -1); [ -z "$reads_files" ] && reads_files=0

# 已知伪实现特征: 用 grep "stub|恒返|恒值" 字样过关(删stub即过, 实现未变) 或 只判 spec 文档存在
stub_grep=$(printf '%s' "$src" | grep -vE '^[[:space:]]*#' | grep -cE 'grep .*(stub|恒返|恒值)' | head -1); [ -z "$stub_grep" ] && stub_grep=0
doc_exist=$(printf '%s' "$src" | grep -vE '^[[:space:]]*#' | grep -cE '\[ -f .*spec/|\[ -f .*docs/' | head -1); [ -z "$doc_exist" ] && doc_exist=0

fake=0
# 已知伪: grep stub 字样过关
if [ "$stub_grep" -gt 0 ]; then
  fake=1; reason="grep stub/恒返 字样过关（删 stub 即过，实现未变，§0.4 禁）"
elif [ "$echo_count" -gt 0 ] && [ "$has_real_cmd" -eq 0 ] && [ "$content_scan" -eq 0 ] && [ "$reads_files" -eq 0 ]; then
  fake=1; reason="只 echo PASS（$echo_count 处），无真实命令/内容扫描"
# 只判文件存在 + 行数，无行为 无内容扫描 → 伪
elif [ "$file_check" -gt 0 ] && [ "$has_real_cmd" -eq 0 ] && [ "$content_scan" -eq 0 ] && [ "$reads_files" -eq 0 ]; then
  fake=1; reason="只判文件存在（$file_check 处），无行为/内容扫描"
fi

if [ "$fake" -eq 1 ]; then
  echo "no_fake: $name 伪实现 — ${reason}（${lines} 行）"
  exit 1
fi
echo "no_fake: $name 真实实现（${lines} 行，真实命令 $has_real_cmd 处）"
exit 0
