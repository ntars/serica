// 自研链接路径（判据 3 零外部工具链，§2.1.2 #5）：
// 汇编文本 → 自研汇编器 → .o → 自研链接器 → 可执行 ELF。
package nat

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// SelfLink 用仓内汇编器+链接器把汇编文本链接成可执行文件。
// 现状：x86_64（ELF）。指令集未覆盖的指令被汇编器跳过（stderr 记录）——
// 若关键指令（leave/ret）缺失则产物不可执行，返回错让调用方降级。
// 成功返回 nil；失败返回错，调用方按环境边界降级到 cc（D-0043）。
func SelfLink(汇编文本, 输出 string, 目标 string) error {
	// 架构一致性：产物架构必须与主机一致，否则不可执行
	if 目标 == "x86_64" && runtime.GOARCH != "amd64" {
		return fmt.Errorf("自研链接产物 %s 与主机 %s 架构不符（本机能用：arm64）", 目标, runtime.GOARCH)
	}
	if 目标 == "arm64" && runtime.GOARCH != "arm64" {
		return fmt.Errorf("自研链接 arm64 暂用 ARM 汇编（非 AT&T），未覆盖（本机能用：amd64）")
	}
	临时, 错 := os.MkdirTemp("", "serica-selflink-")
	if 错 != nil {
		return 错
	}
	defer os.RemoveAll(临时)
	目标路径 := filepath.Join(临时, "prog.o")
	if 错 := 汇编到O(汇编文本, 目标路径); 错 != nil {
		return 错
	}
	// 关键指令完整性检查：leave(0xc9) + ret(0xc3) 必须都存在
	段, 错 := os.ReadFile(目标路径)
	if 错 != nil {
		return 错
	}
	if !bytes.Contains(段, []byte{0xc9}) || !bytes.Contains(段, []byte{0xc3}) {
		return fmt.Errorf("汇编产物缺关键指令（leave/ret 被跳过，指令集不完整）")
	}
	return 链接到可执行([]string{目标路径}, 输出)
}
