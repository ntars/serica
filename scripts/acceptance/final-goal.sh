#!/bin/bash
# 最终目标总门禁（待做清单 §0.3 硬门禁 #1）
# 逐条调用各项门禁并汇总；退出码 0 = 全部通过，1 = 任一失败。
# 用法：bash scripts/acceptance/final-goal.sh
set -u
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica：先 make build"; exit 2; }

fail=0
step() {
  label="$1"; shift
  echo "== $label =="
  # G-05: 若该步是 acceptance 脚本, 先 no_fake 检测伪实现
  for a in "$@"; do
    case "$a" in
      *acceptance/*.sh)
        base=$(basename "$a")
        if ! bash scripts/acceptance/no_fake.sh "$base" >/tmp/nofake.$$ 2>&1; then
          cat /tmp/nofake.$$
          echo "-> $label FAIL（伪实现拦截，no_fake 判不可信）"
          fail=1
          rm -f /tmp/nofake.$$
          return
        fi
        rm -f /tmp/nofake.$$
        ;;
    esac
  done
  "$@"
  code=$?
  if [ $code -eq 0 ]; then
    echo "-> $label PASS"
  else
    echo "-> $label FAIL (exit $code)"
    fail=1
  fi
}

# G-05: 总门禁开头先跑 independent.sh, I1–I4 任一 FAIL 则最终目标不成立
echo "== 独立完整判定 (I1–I4) =="
if bash scripts/acceptance/independent.sh; then
  echo "-> 独立完整判定 PASS"
else
  echo "-> 最终目标：不成立（独立完整判定 I1–I4 未满足）"
  fail=1
fi

# 判据 12：语言规格齐（§2.13 十二类）
step "判据12 规格完整" bash scripts/acceptance/spec-complete.sh

# 判据 13：库与组件（§2.14）
step "判据13 标准库" bash scripts/acceptance/stdlib.sh

# 判据 10：中文正则（§2.10）
step "判据10 中文正则" bash scripts/acceptance/regex.sh

# 判据 11：中文证明（§2.11）
step "判据11 中文证明" bash scripts/acceptance/proof.sh

# 判据 14：质量与安全（§2.15）
step "判据14 质量门禁" bash scripts/acceptance/quality.sh

# 判据 15：发布与 LTS（§2.16）
step "判据15 发布LTS" bash scripts/acceptance/release.sh --check

# 判据 16：标准化合规（§2.17）
step "判据16 合规" bash scripts/acceptance/compliance.sh

# 判据 17：教育社区（§2.18）
step "判据17 教育社区" bash scripts/acceptance/edu.sh

# G-08 文档诚实门禁：禁词（自举/完全自研/零外部依赖/零桩/全部PASS）一致性
step "文档诚实(禁词)" bash scripts/acceptance/doc_honest.sh

# 判据 3/4：自研编译链 + 零桩（§2.1 + §2.3）
step "判据3/4 自研零桩" bash scripts/acceptance/selfcontained.sh

# 自举闭环（§0.3 #4）
step "自举验证" ./serica selfhost --verify

# 判据 2：词法层对偶 100%（T-M9-01，§2.1.1 #1）——正例 100% 或已登记口径差（R-SER-458）
step "判据2 词法对偶" timeout 120 bash scripts/acceptance/lexdual.sh

# 词表 / 符号表（判据 3）
step "词表118" timeout 60 bash scripts/acceptance/wordtable.sh

# 一致性（判据 2）
step "一致性" timeout 120 ./serica test tests/一致性/

echo ""
if [ $fail -eq 0 ]; then
  echo "最终目标：全部 PASS"
else
  echo "最终目标：不成立（存在 FAIL / 独立完整 I1–I4 未满足 / 伪实现拦截，见上）"
fi
exit $fail
