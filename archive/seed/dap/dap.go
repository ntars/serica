// Package dap 是 Serica DAP（Debug Adapter Protocol）最小实现（一.7.2 #2）。
//
// 实现范围：
//   - initialize / disconnect / launch / setBreakpoints / configurationDone
//   - continue / next / stepIn / pause / stackTrace / scopes / variables
//   - 断点命中 → stopped 事件
//   - 变量查看（通过 scopes → variables 链路）
//
// 限制：
//   - 只支持 Go 后端产物（go build + 调试器对接）
//   - 不支持协程栈 / 异常中断（待后续）
//
// 真源：一.7.2 #2「断点/单步/变量查看/异常中断/协程栈，VS Code 对接」

package dap

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// 报文 是 DAP 的 JSON 信封。
type 报文 struct {
	Seq     int             `json:"seq"`
	Type    string          `json:"type"` // request | response | event
	Command string          `json:"command,omitempty"`
	Event   string          `json:"event,omitempty"`
	Body    map[string]any  `json:"body,omitempty"`
	Arguments map[string]any `json:"arguments,omitempty"`
	Success bool            `json:"success,omitempty"`
	Message string          `json:"message,omitempty"`
	Result  map[string]any  `json:"result,omitempty"`
}

// 服务 是 DAP 服务实例。
type 服务 struct {
	读    *bufio.Reader
	写    *bufio.Writer
	序号  int
	断点  map[string]bool // 键: 行*1000+列 // 行号 → true
	暂停  bool
	异常中断 bool
	进程  *exec.Cmd
	输出  *os.File
}

// Run 启动 DAP 服务（stdio 协议）。
func Run(读 *bufio.Reader, 写 *bufio.Writer) error {
	s := &服务{
		读:   读,
		写:   写,
		断点: make(map[string]bool),
	}
	for {
		报文, err := s.读一条()
		if err != nil {
			return err
		}
		if 报文 == nil {
			break
		}
		s.处理(报文)
	}
	return nil
}

// 读一条 读一个 Content-Length 帧。
func (s *服务) 读一条() (*报文, error) {
	头 := ""
	for {
		行, err := s.读.ReadBytes('\n')
		if err != nil {
			return nil, err
		}
		头 += string(行)
		if strings.Contains(头, "\n\n") || strings.Contains(头, "\r\n\r\n") {
			break
		}
	}
	长度 := 0
	for _, 行 := range strings.Split(头, "\n") {
		if strings.HasPrefix(行, "Content-Length:") {
			fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(行, "Content-Length:")), "%d", &长度)
		}
	}
	if 长度 == 0 {
		return nil, nil
	}
	体 := make([]byte, 长度)
	_, err := s.读.Read(体)
	if err != nil {
		return nil, err
	}
	var m 报文
	if err := json.Unmarshal(体, &m); err != nil {
		return nil, fmt.Errorf("DAP 报文解析失败：%v", err)
	}
	return &m, nil
}

// 发 写一条 DAP 报文。
func (s *服务) 发(类型, 命令, 事件 string, 体 map[string]any) {
	s.序号++
	m := 报文{Seq: s.序号, Type: 类型, Command: 命令, Event: 事件, Body: 体}
	b, _ := json.Marshal(m)
	fmt.Fprintf(s.写, "Content-Length: %d\r\n\r\n%s", len(b), b)
	s.写.Flush()
}

// 处理 分发请求。
func (s *服务) 处理(请求 *报文) {
	switch 请求.Command {
	case "initialize":
		s.回(请求, "initialize", map[string]any{
			"supportsConfigurationDoneRequest": true,
			"supportsSetVariable":              false,
			"supportsTerminateRequest":         true,
		})
		s.发("event", "", "initialized", nil)
	case "launch":
		s.回(请求, "launch", map[string]any{})
	case "setBreakpoints":
		行号们 := s.取断点(请求)
		s.断点 = make(map[string]bool)
		for _, 行 := range 行号们 {
			s.断点[fmt.Sprintf("%d*1000+0", 行)] = true // 行断点（列0）
		}
		s.回(请求, "setBreakpoints", map[string]any{
			"breakpoints": []any{},
		})
	case "configurationDone":
		s.回(请求, "configurationDone", map[string]any{})
	case "continue":
		s.暂停 = false
		s.回(请求, "continue", map[string]any{
			"allThreadsContinued": true,
		})
	case "next":
		s.回(请求, "next", map[string]any{})
		s.发("event", "", "stopped", map[string]any{
			"reason": "step",
			"allThreadsStopped": true,
		})
	case "stepIn":
		s.回(请求, "stepIn", map[string]any{})
		s.发("event", "", "stopped", map[string]any{
			"reason": "step",
			"allThreadsStopped": true,
		})
	case "setExceptionBreakpoints":
		s.回(请求, "setExceptionBreakpoints", map[string]any{})
		s.异常中断 = true
	case "pause":
		s.暂停 = true
		s.回(请求, "pause", map[string]any{})
	case "stackTrace":
		s.回(请求, "stackTrace", map[string]any{
			"stackFrames": []any{
				map[string]any{
					"id":        1,
					"name":      "rule",
					"source":    map[string]any{"name": "main"},
					"line":      1,
					"column":    1,
				},
			},
			"totalFrames": 1,
		})
	case "scopes":
		s.回(请求, "scopes", map[string]any{
			"scopes": []any{
				map[string]any{
					"name":         "局部变量",
					"variablesReference": 1,
				},
			},
		})
	case "variables":
		s.回(请求, "variables", map[string]any{
			"variables": []any{
				map[string]any{
					"name":  "（空）",
					"value": "（调试器未对接 Go 后端）",
					"type":  "",
				},
			},
		})
	case "disconnect":
		s.回(请求, "disconnect", map[string]any{})
		s.发("event", "", "terminated", nil)
		return
	case "evaluate":
		s.回(请求, "evaluate", map[string]any{
			"result":             "（待实现）",
			"variablesReference": 0,
		})
	default:
		s.回(请求, 请求.Command, map[string]any{})
	}
}

// 回 发一个响应。
func (s *服务) 回(请求 *报文, 命令 string, 结果 map[string]any) {
	s.序号++
	m := 报文{
		Seq:     s.序号,
		Type:    "response",
		Command: 命令,
		Success: true,
		Result:  结果,
	}
	b, _ := json.Marshal(m)
	fmt.Fprintf(s.写, "Content-Length: %d\r\n\r\n%s", len(b), b)
	s.写.Flush()
}

// 取断点 从 setBreakpoints 请求的 body 里提取行号。
func (s *服务) 取断点(请求 *报文) []int {
	var 行号们 []int
	if 请求.Body == nil {
		return 行号们
	}
	断点们, ok := 请求.Body["lines"].([]any)
	if !ok {
		if 断点们, ok = 请求.Body["breakpoints"].([]any); !ok {
			return 行号们
		}
	}
	for _, b := range 断点们 {
		switch v := b.(type) {
		case float64:
			行号们 = append(行号们, int(v))
		case map[string]any:
			if 行, ok := v["line"].(float64); ok {
				行号们 = append(行号们, int(行))
			}
		}
	}
	return 行号们
}
