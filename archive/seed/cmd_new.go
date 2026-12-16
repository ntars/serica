package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// cmdNew 是 `serica new <类型> <名字>` 的实现（一.8 #3 项目模板）。
//
// 五类模板：
//
//	serica new cli <名字>       # CLI 命令行程序
//	serica new server <名字>    # 服务端（网络监听）
//	serica new ui <名字>        # UI 跨端（界面段）
//	serica new embedded <名字>  # 嵌入式（裸机最小）
//	serica new lib <名字>       # 库（纯导出函数）
//
// 生成目录结构：
//
//	<名字>/
//	  serica.mod
//	  主程序.serica          # CLI/server/ui/embedded
//	  <名字>.serica          # lib
//
// 真源：一.8 #3「CLI / 服务端 / UI 跨端 / 嵌入式 / 库 五类模板」

var 模板列表 = map[string]string{
	"cli":       "命令行程序",
	"server":    "服务端",
	"ui":        "UI 跨端",
	"embedded":  "嵌入式",
	"lib":       "库",
}

func cmdNew(args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "用法：serica new <cli|server|ui|embedded|lib> <名字>")
		fmt.Fprintln(os.Stderr, "  模板类型：")
		for k, v := range 模板列表 {
			fmt.Fprintf(os.Stderr, "    %-10s %s\n", k, v)
		}
		os.Exit(1)
	}
	类型 := args[0]
	名字 := args[1]
	if _, ok := 模板列表[类型]; !ok {
		fmt.Fprintf(os.Stderr, "未知模板类型：%s（支持 cli/server/ui/embedded/lib）\n", 类型)
		os.Exit(1)
	}
	if err := os.MkdirAll(名字, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "创建目录 %s 失败：%v\n", 名字, err)
		os.Exit(1)
	}
	// serica.mod
	mod := fmt.Sprintf("模块：%s\n版本：0.1.0\n描述：%s 模板\n", 名字, 模板列表[类型])
	if err := os.WriteFile(filepath.Join(名字, "serica.mod"), []byte(mod), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "写 serica.mod 失败：%v\n", err)
		os.Exit(1)
	}
	// 主源文件
	源 := 模板源码(类型, 名字)
	文件名 := 名字 + ".serica"
	if 类型 != "lib" {
		文件名 = "主程序.serica"
	}
	if err := os.WriteFile(filepath.Join(名字, 文件名), []byte(源), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "写 %s 失败：%v\n", 文件名, err)
		os.Exit(1)
	}
	fmt.Printf("已创建 %s/%s 模板（%s）：\n", 名字, 类型, 模板列表[类型])
	fmt.Printf("  serica.mod\n  %s\n", 文件名)
	fmt.Printf("构建：cd %s && serica build %s\n", 名字, 文件名)
}

// 模板源码 按类型生成 Serica 源文件。篇名用「项目」占位，避免 ASCII 标识符。
func 模板源码(类型, 名字 string) string {
	switch 类型 {
	case "cli":
		return "《项目》\n\n设定：甲〈整数〉。\n\n规则：\n甲记为1。\n段结束。\n\n输出：甲。\n"
	case "server":
		return "《项目》\n\n设定：端口〈整数〉。\n\n规则：\n端口记为8080。\n段结束。\n\n输出：端口。\n"
	case "ui":
		return "《项目》\n\n设定：宽〈整数〉、高〈整数〉。\n\n规则：\n宽记为屏幕宽【】。\n高记为屏幕高【】。\n段结束。\n\n输出：宽、高。\n"
	case "embedded":
		return "《项目》\n\n设定：甲〈整数〉。\n\n规则：\n甲记为42。\n段结束。\n\n输出：甲。\n"
	case "lib":
		return "《项目》\n\n导出：加倍。\n\n函数：加倍，参数为甲〈整数〉，结果为整数。\n返回甲乘以2。\n段结束。\n"
	}
	return ""
}
