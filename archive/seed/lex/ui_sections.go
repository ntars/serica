package lex

import (
	"strings"
	"unicode/utf8"
)

// UI 段标签词 从当前位置尝试匹配一个 UI DSL 段标签（带全角冒号）。
// 只在行首（column==1）尝试，避免误匹配记录字段名（如 `状态〈列表...〉`）。
// 成功时返回 Token 并推进位置；失败时返回 nil, false。
func (l *Lexer) UI段标签词() (*Token, bool) {
	if l.column != 1 {
		return nil, false
	}
	chars := l.nextChars(4) // 最长 UI 段标签 2 字 + 冒号 = 3 字符
	映射 := map[string]TokenType{
		"界面：": TOK_界面,
		"组件：": TOK_组件,
		"状态：": TOK_状态,
		"布局：": TOK_布局,
		"事件：": TOK_事件,
	}
	for 词, tokType := range 映射 {
		if strings.HasPrefix(chars, 词) {
			wordLen := utf8.RuneCountInString(词)
			tok := Token{
				Type:    tokType,
				Literal: 词,
				Line:    l.line,
				Column:  l.column,
			}
			for j := 0; j < wordLen; j++ {
				l.advance()
			}
			return &tok, true
		}
	}
	return nil, false
}
