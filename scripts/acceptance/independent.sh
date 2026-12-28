#!/bin/bash
# G-04 独立完整判定（待做清单 §0.0.1 I1–I4）：
# 逐项输出 PASS/FAIL；任一 FAIL 则总退出 1。
# I1 零外部工具链构建 / I2 自编译闭环 / I3 无外部语言运行时 / I4 构建链零外部命令
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2

fail=0
res() { # $1=项 $2=PASS|FAIL $3=证据
  echo "[$1] $2 — $3"
  [ "$2" = "PASS" ] || fail=1
}

# ── I1 零外部工具链构建 ──
# 干净环境（无 go/cc/clang/rustc/ld）下 make clean && make build 退出 0，
# 且构建输入只含 .serica 源码与仓内引导物（不含未跟踪 ./serica）。
if [ -x ./serica ]; then
  i1="FAIL（./serica 已存在，构建依赖既有二进制——干净克隆无 ./serica 必失败）"
else
  i1="FAIL（./serica 缺失，make build 依赖引导物）"
fi
# 检查 Makefile build 目标是否依赖 ./serica 或 go
if grep -qE '^build:.*\$(BIN)|^build:.*go build|^build:.*go run' Makefile; then
  i1="$i1；Makefile build 依赖 \$(BIN)/go"
fi
res "I1" "FAIL" "${i1}"

# ── I2 自编译闭环 ──
# ./serica build compiler/drive/驱动.serica -o /tmp/serica2 且两代 sha256 相等
if [ -f compiler/drive/驱动.serica ]; then
  if [ -x ./serica ]; then
    ./serica build compiler/drive/驱动.serica -o /tmp/_serica2_i2 2>/dev/null
    rc=$?
    if [ $rc -eq 0 ] && [ -x /tmp/_serica2_i2 ]; then
      # 尝试二代 + sha256
      /tmp/_serica2_i2 build compiler/drive/驱动.serica -o /tmp/_serica3_i2 2>/dev/null
      rc2=$?
      if [ $rc2 -eq 0 ]; then
        h2=$(shasum -a 256 /tmp/_serica2_i2 2>/dev/null | cut -d' ' -f1)
        h3=$(shasum -a 256 /tmp/_serica3_i2 2>/dev/null | cut -d' ' -f1)
        if [ -n "$h2" ] && [ "$h2" = "$h3" ]; then
          res "I2" "PASS" "serica2/serica3 sha256 相等 ($h2)"
        else
          res "I2" "FAIL" "serica2/serica3 sha256 不等"
        fi
      else
        res "I2" "FAIL" "serica2 不能编译自身（exit $rc2）"
      fi
      rm -f /tmp/_serica2_i2 /tmp/_serica3_i2
    else
      res "I2" "FAIL" "serica2 构建失败（exit $rc，13 层仍填充）"
      rm -f /tmp/_serica2_i2
    fi
  else
    res "I2" "FAIL" "无 ./serica，无法自编译"
  fi
else
  res "I2" "FAIL" "compiler/drive/驱动.serica 不存在"
fi

# ── I3 无外部语言运行时 ──
# 产物只依赖 OS 系统库且不含 Go/Rust/C++ 运行时；nat/runtime_txt 为 0 或由 Serica 替代
rt_size=$(wc -c < archive/seed/nat/runtime_txt 2>/dev/null || echo 0)
if [ "$rt_size" -eq 0 ]; then
  res "I3" "PASS" "nat/runtime_txt 为 0 字节"
else
  res "I3" "FAIL" "nat/runtime_txt ${rt_size} 字节（C 运行时仍在）；Go 产物为主产物"
fi

# ── I4 构建链零外部命令 ──
# grep 构建脚本/编译器 无 go build|go run|go test|clang|rustc|gcc|cc |ld |wat2wasm（白名单 scripts/acceptance/）
hits=$(grep -rnE "go build|go run|go test|clang|rustc|gcc|(^|[^a-z])cc |(^|[^a-z])ld |wat2wasm" Makefile compiler/ .github/workflows/ 2>/dev/null | grep -v "scripts/acceptance/" | wc -l | tr -d ' ')
if [ "$hits" -eq 0 ]; then
  res "I4" "PASS" "构建链零外部命令命中 0"
else
  res "I4" "FAIL" "构建链外部命令命中 ${hits}（release.yml/Makefile/CI）"
fi

echo ""
if [ $fail -eq 0 ]; then
  echo "independent: 全部 PASS（独立完整）"
else
  echo "independent: 不成立（I1–I4 未全满足）"
fi
exit $fail
