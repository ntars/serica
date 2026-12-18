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

GO ?= go
BIN ?= ./serica

all: build

# 构建只走 Go 种子。§2.1 自研链完成后此回退路径即删除，改为纯 Serica 构建。
build:
	$(GO) build -o $(BIN) ./archive/seed

test:
	$(GO) test ./...

consistency:
	$(GO) run ./seed test tests/一致性/

stdlib:
	$(GO) run ./seed test tests/标准库/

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
	$(GO) run ./seed gate

acceptance-verify:
	$(GO) run ./seed acceptance --verify

clean:
	rm -f $(BIN)
	rm -rf bin

.PHONY: all build test consistency stdlib four-targets examples converter accept gate acceptance-verify clean
