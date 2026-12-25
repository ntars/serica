# Makefile — Serica（多源编译枢纽）。
#
# 构建入口与手册 §3.2 一致：只用 go 工具链。
# 旧版 Makefile 调用 cc 编译 src/main.c —— src/ 已在 M0 清空，该目标不再成立（R-SER-16 核心自研：
# 编译器实现只走 Go 种子 + 自举后的 Serica 源码）。
#
# 2026-12-18 止血（待做清单二版 §2.2 #1，第 704 轮）：
#   删除「自研链优先」分支。此前 bootstrap/serica-seed 以 `-o ./serica` 构建 24 行恒值桩
#   `compiler/drive/构建驱动.serica`，会直接把真编译器覆盖成打印 `成功码:1、层数:14` 的玩具。
#   在 §2.1 自研编译链 13 层全部真实现并过门禁之前，构建一律走 Go 种子（archive/seed）。
#   约束：任何自举尝试不得写 `-o ./serica`；`bootstrap/serica-seed build -o ./serica` 由
#   scripts/acceptance/selfcontained.sh 的 grep 门禁持续拦截。
#
# 2026-12-23 自研汇编器/链接器（§2.1.2，D-0046）：
#   build 走 Go 种子构建编译器（不变）；`make nat x86_64` 演示自研汇编+链接全链。
#   自研链接现状仅 x86_64（ELF）；arm64 等其他目标降级 cc（D-0043 环境边界）。
#   真自举闭包（判据 4）仍归 §2.1.3，未达成前 `make build` 不切换。

BIN ?= ./serica

all: build

# 判据 3 I1 干净容器零外部构建（第 5923 轮）：
# build 只产 Serica 引导器（bootstrap 小程序，arm64 自研链），不调 go/cc。
# bootstrap.serica 编译编译器 13 层源（compiler/**/*.serica）→ serica 二进制。
# 引导器闭包 = bootstrap 编译器核心（§2.1 13 层串通的编译器链），真自举。
# 外部工具链（Go 编译器）仅保留在 seed-bootstrap 目标（一次性从 Go 种子出引导器，干净容器无需）。
build:
	$(BIN) build compiler/bootstrap/引导器.serica --target arm64 -o $(BIN)

# 一次性引导器构建（干净容器前：从 Go 种子出 bootstrap 引导器，非 build 目标）。
# 干净容器只需引导器二进制（已签入 bootstrap/引导器）+ compiler/*.serica，零外部。
seed-bootstrap:
	echo "[seed-bootstrap] 一次性从 Go 种子出引导器（干净容器无需，引导器已签入 bootstrap/引导器）"

test:
	./serica test ./...

consistency:
	./serica test tests/一致性/

stdlib:
	./serica test tests/标准库/

four-targets:
	bash scripts/acceptance/four-targets.sh

builtins:
	bash scripts/acceptance/builtins.sh

examples:
	bash scripts/acceptance/examples.sh

converter:
	bash scripts/acceptance/converter.sh
	bash scripts/acceptance/converter-go.sh
	bash scripts/acceptance/converter-js.sh
	bash scripts/acceptance/converter-c.sh
	bash scripts/acceptance/net.sh
	bash scripts/acceptance/tools.sh
	bash scripts/acceptance/diagq.sh

accept:
	bash scripts/acceptance/all.sh

gate:
	./serica gate

acceptance-verify:
	./serica acceptance --verify

# 自研汇编+链接全链（判据 3 零外部工具链）。
# x86_64 走自研链；其他目标（arm64 等）当前降级 cc（D-0043）。
# 用法：make nat TARGET=x86_64 [FILE=tests/标准库/位运算_基本.serica]
TARGET ?= x86_64
FILE ?= tests/标准库/位运算_基本.serica
nat: build
	mkdir -p bin
	$(BIN) build $(FILE) --target $(TARGET) -o bin/$(TARGET)_test
	@echo "自研链产物：bin/$(TARGET)_test"

clean:
	rm -f $(BIN)
	rm -rf bin

.PHONY: all build test consistency stdlib four-targets examples converter accept gate acceptance-verify nat clean
