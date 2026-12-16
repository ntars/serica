// Package lsp 是 `serica lsp` 的实现：一个最小可用的 LSP 服务端（stdio）。
//
// 手册 §7.3 把「LSP 的完整实现」排在 M7 之后，M7 已完成，所以这里落地它的
// 最小闭环。
//
// 支持的能力（五件套 + 诊断）：
//
//	textDocument/didOpen    → 立即发布诊断
//	textDocument/didChange  → 立即发布诊断
//	textDocument/didSave    → 立即发布诊断
//	textDocument/didClose   → 清空该 uri 的诊断
//	textDocument/completion → 补全（段标签/内置名/词表词/已声明名）
//	textDocument/definition → 跳转定义（名字 → 设定/函数/记录/枚举/常数）
//	textDocument/rename     → 重命名（全文件替换标识符）
//	textDocument/formatting → 格式化（调用 format 包）
//	textDocument/hover      → 悬停（名字 → 类型/签名）
//
// 协议：JSON-RPC 2.0 over stdio，`Content-Length` 帧（LSP 标准传输）。
//
// 定位：LSP 行列从 0 起，编译器从 1 起，这里做 -1 转换。
package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"

	"serica/archive/seed/check"
	"serica/archive/seed/format"
	"serica/archive/seed/lex"
	"serica/archive/seed/parse"
)

// 诊断 是一条与编译器无关的结构化错误。
type 诊断 struct {
	Line    int    // 1 起
	Column  int    // 1 起
	Code    string // E1001 之类
	Message string
}

// 检查 对一段源码跑词法、语法、名字、类型、语义五层，返回全部诊断。
func 检查(源码 string) []诊断 {
	tokens, lexErrs := lex.New(源码).Tokenize()
	if len(lexErrs) > 0 {
		var 出 []诊断
		for _, e := range lexErrs {
			if e.Line == 0 && e.Message == "" {
				continue
			}
			出 = append(出, 诊断{Line: e.Line, Column: e.Column, Code: e.Code(), Message: e.Message})
		}
		if len(出) > 0 {
			return 出
		}
	}
	art, parseErrs := parse.New(tokens).Parse()
	if len(parseErrs) > 0 {
		var 出 []诊断
		for _, e := range parseErrs {
			出 = append(出, 诊断{Line: e.Line, Column: e.Column, Code: e.Code(), Message: e.Message})
		}
		return 出
	}
	if art == nil {
		return nil
	}
	var 出 []诊断
	for _, e := range check.Names(art) {
		出 = append(出, 诊断{Line: e.Line, Column: e.Column, Code: e.Code(), Message: e.Message})
	}
	if len(出) > 0 {
		return 出
	}
	for _, e := range check.Types(art) {
		出 = append(出, 诊断{Line: e.Line, Column: e.Column, Code: e.Code(), Message: e.Message})
	}
	if len(出) > 0 {
		return 出
	}
	for _, e := range check.Semantics(art) {
		出 = append(出, 诊断{Line: e.Line, Column: e.Column, Code: e.Code(), Message: e.Message})
	}
	return 出
}

// ── JSON-RPC 传输 ────────────────────────────────────────────────

type 报文 struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *响应错误           `json:"error,omitempty"`
}

type 响应错误 struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// 服务 持有已打开文档的状态。并发安全（LSP 客户端可能并行发请求）。
type 服务 struct {
	写  *bufio写入器
	锁  sync.Mutex
	文档 map[string]string // uri → 源码
}

// bufio写入器 是最小缓冲写，避免每次 write 一个系统调用。
type bufio写入器 struct {
	w io.Writer
}

func (b *bufio写入器) 发(m any) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(b.w, "Content-Length: %d\r\n\r\n", len(data)); err != nil {
		return err
	}
	_, err = b.w.Write(data)
	return err
}

// 读报文 从 r 读一个 Content-Length 帧。
func 读报文(r *bufio.Reader) (报文, error) {
	var m 报文
	长 := -1
	for {
		行, err := r.ReadString('\n')
		if err != nil {
			return m, err
		}
		行 = strings.TrimRight(行, "\r\n")
		if 行 == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(行), "content-length:") {
			v := strings.TrimSpace(行[len("content-length:"):])
			n, err := strconv.Atoi(v)
			if err != nil {
				return m, fmt.Errorf("Content-Length 不是数字：%q", v)
			}
			长 = n
		}
	}
	if 长 < 0 {
		return m, fmt.Errorf("缺少 Content-Length")
	}
	buf := make([]byte, 长)
	if _, err := io.ReadFull(r, buf); err != nil {
		return m, err
	}
	if err := json.Unmarshal(buf, &m); err != nil {
		return m, fmt.Errorf("报文不是合法 JSON：%w", err)
	}
	return m, nil
}

// 定位 把编译器的 1 起行列转成 LSP 的 0 起 range。
func 定位(行, 列 int) map[string]any {
	if 行 < 1 {
		行 = 1
	}
	if 列 < 1 {
		列 = 1
	}
	return map[string]any{
		"start": map[string]any{"line": 行 - 1, "character": 列 - 1},
		"end":   map[string]any{"line": 行 - 1, "character": 列},
	}
}

// 转诊断 把 诊断 转成 LSP Diagnostic。
func 转诊断(全 []诊断) []map[string]any {
	var 出 []map[string]any
	for _, d := range 全 {
		项 := map[string]any{
			"range":    定位(d.Line, d.Column),
			"severity": 1, // Error
			"source":   "serica",
			"message":  d.Message,
		}
		if d.Code != "" {
			项["code"] = d.Code
		}
		出 = append(出, 项)
	}
	if 出 == nil {
		出 = []map[string]any{}
	}
	return 出
}

// 发布 发一条 textDocument/publishDiagnostics 通知。
func (s *服务) 发布(uri, 源码 string) error {
	s.锁.Lock()
	s.文档[uri] = 源码
	s.锁.Unlock()
	return s.写.发(map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/publishDiagnostics",
		"params": map[string]any{
			"uri":         uri,
			"diagnostics": 转诊断(检查(源码)),
		},
	})
}

// ── LSP 请求参数 ─────────────────────────────────────────────────

type 位置 struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type 请求基 struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Position 位置 `json:"position"`
}

// ── 五件套实现 ───────────────────────────────────────────────────

// 补全 返回段标签、内置名、词表词、已声明名。
func 补全(源码 string, pos 位置) []map[string]any {
	var 出 []map[string]any
	// 段标签
	段标签 := []string{"设定：", "函数：", "通用：", "规则：", "循环：", "匹配：",
		"尝试：", "并行：", "系统：", "汇编：", "例：", "输出：", "导入：",
		"常数：", "类型：", "记录：", "枚举：", "联合：", "输入：", "导出：",
		"锁：", "线程：", "通道："}
	for _, t := range 段标签 {
		出 = append(出, map[string]any{
			"label": t, "kind": 5, // Text
			"detail": "段标签",
		})
	}
	// 内置名
	for _, n := range lex.BuiltinNames() {
		出 = append(出, map[string]any{
			"label": n, "kind": 2, // Method
			"detail": "内置名",
		})
	}
	// 词表词
	for _, w := range lex.WordList() {
		出 = append(出, map[string]any{
			"label": w, "kind": 14, // Keyword
			"detail": "词表词",
		})
	}
	// 已声明名（设定/函数/记录/枚举/常数）
	if tokens, _ := lex.New(源码).Tokenize(); tokens != nil {
		if art, _ := parse.New(tokens).Parse(); art != nil {
			出 = append(出, 已声明名(art)...)
		}
	}
	if 出 == nil {
		出 = []map[string]any{}
	}
	return 出
}

// 已声明名 从 AST 提取所有已声明的名字。
func 已声明名(art *parse.Article) []map[string]any {
	var 出 []map[string]any
	for _, sec := range art.Sections {
		switch s := sec.(type) {
		case *parse.FunctionSection:
			出 = append(出, map[string]any{
				"label": s.Name, "kind": 3, // Function
				"detail": "函数",
			})
			for _, p := range s.Params {
				出 = append(出, map[string]any{
					"label": p.Name, "kind": 2, // Method
					"detail": "参数 " + p.TypeRef,
				})
			}
		case *parse.GenericSection:
			出 = append(出, map[string]any{
				"label": s.Name, "kind": 3, // Function
				"detail": "泛型函数",
			})
		case *parse.RecordSection:
			出 = append(出, map[string]any{
				"label": s.Name, "kind": 7, // Class
				"detail": "记录类型",
			})
		case *parse.EnumSection:
			出 = append(出, map[string]any{
				"label": s.Name, "kind": 11, // Enum
				"detail": "枚举类型",
			})
		case *parse.UnionSection:
			出 = append(出, map[string]any{
				"label": s.Name, "kind": 12, // Interface
				"detail": "联合类型",
			})
		case *parse.ConstSection:
			出 = append(出, map[string]any{
				"label": s.Name, "kind": 13, // Constant
				"detail": "常数",
			})
		}
	}
	return 出
}

// 跳转 返回名字的定义位置（offset）。
func 跳转(源码 string, pos 位置) []map[string]any {
	行 := strings.Split(源码, "\n")
	if pos.Line < 0 || pos.Line >= len(行) {
		return nil
	}
	当前 := 行[pos.Line]
	// 提取光标处的标识符
	标识符 := 取标识符(当前, pos.Character)
	if 标识符 == "" {
		return nil
	}
	// 搜索定义位置
	for i, 行 := range 行 {
		// 搜索设定、函数、记录、枚举、常数定义
		for _, 模式 := range []string{
			设定标记(标识符), 函数标记(标识符), 记录标记(标识符),
			枚举标记(标识符), 常数标记(标识符), 通用标记(标识符),
		} {
			if 模式 != "" && strings.Contains(行, 模式) {
				col := strings.Index(行, 模式)
				return []map[string]any{{
					"range": map[string]any{
						"start": map[string]any{"line": i, "character": col},
						"end":   map[string]any{"line": i, "character": col + len([]rune(标识符))},
					},
				}}
			}
		}
	}
	return nil
}

func 取标识符(行 string, col int) string {
	runes := []rune(行)
	if col < 0 || col >= len(runes) {
		return ""
	}
	// 向左扩展
	start := col
	for start > 0 && isIdentRune(runes[start-1]) {
		start--
	}
	// 向右扩展
	end := col
	for end < len(runes) && isIdentRune(runes[end]) {
		end++
	}
	if start == end {
		return ""
	}
	return string(runes[start:end])
}

func isIdentRune(r rune) bool {
	return r >= 0x4E00 && r <= 0x9FFF || // CJK
		r >= 'a' && r <= 'z' || // ASCII 字母
		r >= 'A' && r <= 'Z' ||
		r == '_'
}

func 设定标记(名 string) string { return "设定：" + 名 }
func 函数标记(名 string) string { return "函数：" + 名 }
func 记录标记(名 string) string { return "记录：" + 名 }
func 枚举标记(名 string) string { return "枚举：" + 名 }
func 常数标记(名 string) string { return "常数：" + 名 }
func 通用标记(名 string) string { return "通用：" + 名 }

// 重命名 返回全文件中所有匹配标识符的替换。
func 重命名(源码 string, pos 位置) []map[string]any {
	行 := strings.Split(源码, "\n")
	if pos.Line < 0 || pos.Line >= len(行) {
		return nil
	}
	标识符 := 取标识符(行[pos.Line], pos.Character)
	if 标识符 == "" {
		return nil
	}
	runes := []rune(标识符)
	长 := len(runes)
	var 出 []map[string]any
	for i, 行 := range 行 {
		cols := 查找所有(行, runes)
		for _, c := range cols {
			出 = append(出, map[string]any{
				"range": map[string]any{
					"start": map[string]any{"line": i, "character": c},
					"end":   map[string]any{"line": i, "character": c + 长},
				},
				"newText": "{{NEW_NAME}}",
			})
		}
	}
	return 出
}

// 查找所有 返回行中所有匹配 rune 序列的起始列。
func 查找所有(行 string, 目标 []rune) []int {
	runes := []rune(行)
	var 出 []int
	if len(目标) == 0 || len(runes) < len(目标) {
		return 出
	}
	for i := 0; i+len(目标) <= len(runes); i++ {
		匹配 := true
		for j, r := range 目标 {
			if runes[i+j] != r {
				匹配 = false
				break
			}
		}
		if 匹配 && (i == 0 || !isIdentRune(runes[i-1])) && (i+len(目标) >= len(runes) || !isIdentRune(runes[i+len(目标)])) {
			出 = append(出, i)
		}
	}
	return 出
}

// 格式化 返回全文替换。
func 格式化(源码 string) []map[string]any {
	行 := strings.Split(源码, "\n")
	格式化后 := format.Format(源码)
	新行 := strings.Split(格式化后, "\n")
	// 如果内容变了，返回一个全文替换
	if 格式化后 != 源码 {
		return []map[string]any{{
			"range": map[string]any{
				"start": map[string]any{"line": 0, "character": 0},
				"end":   map[string]any{"line": len(行) - 1, "character": len([]rune(行[len(行)-1]))},
			},
			"newText": strings.Join(新行, "\n"),
		}}
	}
	return nil
}

// 悬停 返回名字的类型/签名信息。
func 悬停(源码 string, pos 位置) map[string]any {
	行 := strings.Split(源码, "\n")
	if pos.Line < 0 || pos.Line >= len(行) {
		return nil
	}
	标识符 := 取标识符(行[pos.Line], pos.Character)
	if 标识符 == "" {
		return nil
	}
	// 搜索定义
	for _, 前缀 := range []string{"设定：", "函数：", "记录：", "枚举：", "常数：", "通用："} {
		标记 := 前缀 + 标识符
		for _, 行 := range 行 {
			if strings.Contains(行, 标记) {
				return map[string]any{
					"contents": map[string]any{
						"kind":  "markdown",
						"value": "```serica\n" + 行 + "\n```",
					},
				}
			}
		}
	}
	return nil
}

// Run 跑 LSP 主循环，读到 stdin 结束或 exit 时返回。
func Run(in io.Reader, out io.Writer) error {
	s := &服务{写: &bufio写入器{w: out}, 文档: map[string]string{}}
	r := bufio.NewReader(in)
	for {
		m, err := 读报文(r)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			if strings.Contains(err.Error(), "EOF") || strings.Contains(err.Error(), "file already closed") {
				return nil
			}
			return err
		}
		if 错 := s.处理(m); 错 != nil {
			return 错
		}
		if m.Method == "exit" {
			return nil
		}
	}
}

// 处理 分发一条报文；返回非 nil 表示该结束进程。
func (s *服务) 处理(m 报文) error {
	switch m.Method {
	case "":
		return nil // 客户端的响应报文，忽略
	case "initialize":
		return s.写.发(map[string]any{
			"jsonrpc": "2.0",
			"id":      m.ID,
			"result": map[string]any{
				"capabilities": map[string]any{
					"textDocumentSync": 1, // 1 = Full，每次全量重发
					"completionProvider": map[string]any{
						"triggerCharacters": []string{"的", "记为", "输出", "设定", "函数", "记录", "枚举", "常数", "通用"},
					},
					"definitionProvider":  true,
					"renameProvider":      true,
					"documentFormattingProvider": true,
					"hoverProvider":       true,
					"diagnosticProvider": map[string]any{
						"interFileDependencies": false,
						"workspaceDiagnostics":  false,
					},
				},
				"serverInfo": map[string]any{"name": "serica-lsp", "version": "2"},
			},
		})
	case "initialized", "$/setTrace", "workspace/didChangeConfiguration":
		return nil
	case "shutdown":
		return s.写.发(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": nil})
	case "textDocument/didOpen":
		var p struct {
			TextDocument struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"textDocument"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		return s.发布(p.TextDocument.URI, p.TextDocument.Text)
	case "textDocument/didChange":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			ContentChanges []struct {
				Text string `json:"text"`
			} `json:"contentChanges"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		if len(p.ContentChanges) == 0 {
			return nil
		}
		return s.发布(p.TextDocument.URI, p.ContentChanges[len(p.ContentChanges)-1].Text)
	case "textDocument/didSave":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		s.锁.Lock()
		源码, ok := s.文档[p.TextDocument.URI]
		s.锁.Unlock()
		if !ok {
			return nil
		}
		return s.发布(p.TextDocument.URI, 源码)
	case "textDocument/didClose":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		s.锁.Lock()
		delete(s.文档, p.TextDocument.URI)
		s.锁.Unlock()
		return s.写.发(map[string]any{
			"jsonrpc": "2.0",
			"method":  "textDocument/publishDiagnostics",
			"params": map[string]any{
				"uri":         p.TextDocument.URI,
				"diagnostics": []map[string]any{},
			},
		})
	// ── 五件套 ──
	case "textDocument/completion":
		var p 请求基
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		s.锁.Lock()
		源码, ok := s.文档[p.TextDocument.URI]
		s.锁.Unlock()
		if !ok {
			return nil
		}
		return s.写.发(map[string]any{
			"jsonrpc": "2.0",
			"id":      m.ID,
			"result": map[string]any{
				"isIncomplete": false,
				"items":        补全(源码, p.Position),
			},
		})
	case "textDocument/definition":
		var p 请求基
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		s.锁.Lock()
		源码, ok := s.文档[p.TextDocument.URI]
		s.锁.Unlock()
		if !ok {
			return nil
		}
		定义 := 跳转(源码, p.Position)
		return s.写.发(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": 定义})
	case "textDocument/rename":
		var p struct {
			请求基
			NewName string `json:"newName"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		s.锁.Lock()
		源码, ok := s.文档[p.TextDocument.URI]
		s.锁.Unlock()
		if !ok {
			return nil
		}
		替换 := 重命名(源码, p.Position)
		// 替换 {{NEW_NAME}} 为实际新名
		if 替换 != nil {
			for _, r := range 替换 {
				if txt, ok := r["newText"].(string); ok {
					r["newText"] = strings.ReplaceAll(txt, "{{NEW_NAME}}", p.NewName)
				}
			}
		}
		return s.写.发(map[string]any{
			"jsonrpc": "2.0",
			"id":      m.ID,
			"result": map[string]any{
				"changes": map[string]any{
					p.TextDocument.URI: 替换,
				},
			},
		})
	case "textDocument/formatting":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		s.锁.Lock()
		源码, ok := s.文档[p.TextDocument.URI]
		s.锁.Unlock()
		if !ok {
			return nil
		}
		return s.写.发(map[string]any{
			"jsonrpc": "2.0",
			"id":      m.ID,
			"result":  格式化(源码),
		})
	case "textDocument/hover":
		var p 请求基
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil
		}
		s.锁.Lock()
		源码, ok := s.文档[p.TextDocument.URI]
		s.锁.Unlock()
		if !ok {
			return nil
		}
		return s.写.发(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": 悬停(源码, p.Position)})
	}
	// 未知方法：有 id 就回一条「方法不存在」，否则静默（通知无需回应）。
	if len(m.ID) > 0 {
		return s.写.发(map[string]any{
			"jsonrpc": "2.0",
			"id":      m.ID,
			"error":   响应错误{Code: -32601, Message: "未知方法：" + m.Method},
		})
	}
	return nil
}
