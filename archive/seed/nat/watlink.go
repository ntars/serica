// WAT 链接（判据 3 零外部工具链 #3）：把 WAT 文本拼成可被 wasm-tools/工具链接受的
// 单文件模块，不依赖 wasm-ld。
package nat

import (
	"fmt"
	"strings"
)

// WAT链接 把 WAT 文本包成完整模块（模块头尾 + 原样内容）。
// 现状是「文本层链接」：符号解析与重定位由生成器在 WAT 文本层完成，
// 真正的二进制 .wasm 链接留给外部工具链（wasm-ld 属环境边界）。
func WAT链接(wat string) (string, error) {
	if strings.TrimSpace(wat) == "" {
		return "", fmt.Errorf("WAT 为空")
	}
	// 去掉已有的 (module ...) 外层，统一重新包一层
	内 := strings.TrimSpace(wat)
	内 = strings.TrimPrefix(内, "(module")
	内 = strings.TrimSuffix(内, ")")
	// 计算剩余括号深度：外层 (module 占一层，若已有完整 module 则剩 0
	深度 := 0
	已平衡 := false
	for i := 0; i < len(内); i++ {
		switch 内[i] {
		case '(':
			深度++
		case ')':
			深度--
			if 深度 == 0 {
				已平衡 = true
			}
		}
	}
	// 若内容自身括号已平衡（原本就是完整模块），直接返回
	if 已平衡 && strings.HasPrefix(strings.TrimSpace(wat), "(module") {
		return wat, nil
	}
	return "(module\n" + strings.TrimSpace(wat) + "\n)", nil
}
