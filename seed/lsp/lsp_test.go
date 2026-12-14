package lsp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const 测试源码 = `《测试篇》

设定：甲〈整数〉、乙〈文本〉。

函数：计算，参数为丙〈整数〉，结果为整数。
返回丙加上1。
段结束。

规则：
甲记为计算【3】。
乙记为「测试」。
段结束。

输出：甲、乙。
`

func 发LSP(t *testing.T, 方法 string, 参数 map[string]any, id int) map[string]any {
	t.Helper()
	// 构造 initialize
	initParams := map[string]any{
		"processId":  1,
		"rootUri":    nil,
		"capabilities": map[string]any{},
	}
	initBytes, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      0,
		"method":  "initialize",
		"params":  initParams,
	})
	// 构造目标请求
	reqBytes, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  方法,
		"params":  参数,
	})
	// 构造 didOpen
	openParams := map[string]any{
		"textDocument": map[string]any{
			"uri":  "file:///test.serica",
			"text": 测试源码,
			"version": 1,
		},
	}
	openBytes, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params":  openParams,
	})
	// 构造 exit
	exitBytes, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      99,
		"method":  "exit",
	})

	var buf bytes.Buffer
	写帧 := func(data []byte) {
		buf.WriteString("Content-Length: " + intToStr(len(data)) + "\r\n\r\n")
		buf.Write(data)
	}
	写帧(initBytes)
	写帧(openBytes)
	写帧(reqBytes)
	写帧(exitBytes)

	// 运行 LSP
	_ = Run(&buf, &buf) // 简化：用同一个 buffer

	// 解析响应
	var 响应 []map[string]any
	剩余 := buf.String()
	for {
		剩余 = strings.TrimPrefix(剩余, "")
		idx := strings.Index(剩余, "\r\n\r\n")
		if idx < 0 {
			break
		}
		头 := 剩余[:idx]
		剩余 = 剩余[idx+4:]
		var 长 int
		for _, 行 := range strings.Split(头, "\r\n") {
			if strings.HasPrefix(行, "Content-Length:") {
				长, _ = atoi(strings.TrimSpace(strings.TrimPrefix(行, "Content-Length:")))
			}
		}
		if 长 <= 0 || 长 > len(剩余) {
			break
		}
		var m map[string]any
		if json.Unmarshal([]byte(剩余[:长]), &m) == nil {
			响应 = append(响应, m)
		}
		剩余 = 剩余[长:]
	}
	// 找到目标 id 的响应
	for _, m := range 响应 {
		if idVal, ok := m["id"]; ok {
			if 转int(idVal) == id {
				return m
			}
		}
	}
	t.Fatalf("未找到 id=%d 的响应", id)
	return nil
}

func intToStr(n int) string {
	return strings.TrimSpace(strings.Join(strings.Fields(string(rune('0'+byte(n%10)))), ""))
}

func 转int(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	}
	return 0
}

func atoi(s string) (int, error) {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n, nil
}

func Test补全(t *testing.T) {
	出 := 补全(测试源码, 位置{Line: 8, Character: 5})
	if len(出) == 0 {
		t.Error("补全应返回非空列表")
	}
	// 检查包含段标签
	找到 := false
	for _, 项 := range 出 {
		if 项["label"] == "函数：" {
			找到 = true
			break
		}
	}
	if !找到 {
		t.Error("补全应包含「函数：」段标签")
	}
}

func Test跳转(t *testing.T) {
	// 跳转到「计算」的定义（第 5 行：函数：计算，参数为丙〈整数〉，结果为整数。）
	// 位置 0 起，line=4 是第 5 行；「计算」在 column 4-5
	出 := 跳转(测试源码, 位置{Line: 4, Character: 4})
	if 出 == nil {
		t.Error("跳转「计算」应返回定义位置")
	} else if len(出) == 0 {
		t.Error("跳转「计算」应返回非空结果")
	}
}

func Test重命名(t *testing.T) {
	// 重命名「甲」
	出 := 重命名(测试源码, 位置{Line: 8, Character: 0})
	if 出 == nil {
		// 甲 在设定行
		出 = 重命名(测试源码, 位置{Line: 2, Character: 3})
	}
	if 出 == nil || len(出) == 0 {
		t.Error("重命名「甲」应返回替换列表")
	}
}

func Test悬停(t *testing.T) {
	// 悬停在「甲」上
	出 := 悬停(测试源码, 位置{Line: 2, Character: 3})
	if 出 == nil {
		t.Error("悬停「甲」应返回类型信息")
	}
}

func Test格式化(t *testing.T) {
	出 := 格式化(测试源码)
	if 出 != nil && len(出) == 0 {
		t.Error("格式化不应返回空列表")
	}
	// 如果源码已格式化，应返回 nil
	if 出 != nil {
		for _, r := range 出 {
			if _, ok := r["newText"]; !ok {
				t.Error("格式化替换应有 newText")
			}
		}
	}
}

func Test检查(t *testing.T) {
	诊断 := 检查(测试源码)
	if len(诊断) > 0 {
		for _, d := range 诊断 {
			t.Logf("诊断: %s %s", d.Code, d.Message)
		}
		t.Errorf("测试源码不应有诊断，但有 %d 条", len(诊断))
	}
}
