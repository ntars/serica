#!/bin/bash
# G-08 禁词门禁（待做清单 §2.0）：
# 扫描 README/CHANGELOG/docs/TODO(全) + PROGRESS(近200行)，对「自举/完全自研/零外部依赖/零桩/全部 PASS」等宣称检查。
# 命中禁词即打印 文件:行号 并 exit 1，除非该行同时含【未达成】标记。
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2

FORBIDDEN='已实现自举|自举链闭合|零外部依赖|完全自研|零桩|目标 complete|self-hosted|selfhosted|17/17 全部 PASS|最终目标：全部 PASS'
OUT=/tmp/doc_honest_$$
: > "$OUT"

check_range() {
  local f="$1" tailonly="$2"
  [ -f "$f" ] || return
  local body
  if [ "$tailonly" = "1" ]; then
    body=$(tail -200 "$f" | grep -nE "$FORBIDDEN" | grep -v "【未达成】")
  else
    body=$(grep -nE "$FORBIDDEN" "$f" 2>/dev/null | grep -v "【未达成】")
  fi
  [ -n "$body" ] || return
  while IFS= read -r h; do
    [ -n "$h" ] && echo "$f:$h" >> "$OUT"
  done <<< "$body"
}

for f in README.md README.zh-CN.md CHANGELOG.md TODO.md; do check_range "$f" 0; done
for f in docs/*.md; do check_range "$f" 0; done
check_range "PROGRESS.md" 1
# T-02: PROGRESS 近200行灌水段（全绿确认/目标complete 无命令输出）→ 拦
if [ -f "PROGRESS.md" ]; then
  g=$(tail -200 PROGRESS.md | grep -E "全绿确认|目标 complete" | grep -vE "命令[:：]|退出码[:：]|【未达成】" | wc -l | head -1)
  [ -z "$g" ] && g=0
  if [ "$g" -gt 0 ]; then
    echo "PROGRESS.md(近200): ${g} 处灌水段（全绿确认/目标complete 无命令输出，§2.2 T-02）" >> "$OUT"
  fi
fi

n=$(grep -c . "$OUT" 2>/dev/null | head -1); [ -z "$n" ] && n=0
if [ "$n" -gt 0 ]; then
  cat "$OUT"
  echo ""
  echo "doc_honest: FAIL（禁词命中 ${n} 处，宣称与独立完整判定 I1–I4 不符）"
  rm -f "$OUT"
  exit 1
fi
echo "doc_honest: PASS（无失实宣称）"
rm -f "$OUT"
exit 0
