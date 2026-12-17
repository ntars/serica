package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// 增量构建：基于源文件内容哈希的依赖缓存。
// 缓存目录：.serica-cache/<目标>/<源文件哈希>.json
// 缓存内容：{哈希, 修改时间, 输出, 目标, 时间戳}
// 命中条件：源文件内容哈希不变 + 目标不变 → 跳过编译，复用上次输出。

// 缓存条目 存储一次构建的结果。
type 缓存条目 struct {
	Sha   string    `json:"sha"`
	Mtime time.Time `json:"mtime"`
	Out   string    `json:"out"`
	Tgt   string    `json:"target"`
	Ts    time.Time `json:"ts"`
}

// 计算哈希 对文件内容做 SHA-256 摘要（前 8 字节 hex，16 字符）。
func 计算哈希(路径 string) (string, error) {
	内容, err := os.ReadFile(路径)
	if err != nil {
		return "", err
	}
	摘要 := sha256.Sum256(内容)
	return fmt.Sprintf("%x", 摘要[:8]), nil
}

// 查缓存 检查缓存是否存在且命中。
func 查缓存(缓存目录 string, 源文件 string, 目标 string) (string, bool) {
	哈希, err := 计算哈希(源文件)
	if err != nil {
		return "", false
	}
	缓存文件 := filepath.Join(缓存目录, 目标, 哈希+".json")
	数据, err := os.ReadFile(缓存文件)
	if err != nil {
		return "", false
	}
	var 条目 缓存条目
	if err := json.Unmarshal(数据, &条目); err != nil {
		return "", false
	}
	// 验证输出文件仍存在
	if _, err := os.Stat(条目.Out); err != nil {
		return "", false
	}
	return 条目.Out, true
}

// 记录构建 在构建成功后调用，写入缓存。
func 记录构建(源文件 string, 输出 string, 目标 string) {
	缓存目录 := ".serica-cache"
	if 环境, ok := os.LookupEnv("SERICA_CACHE"); ok {
		缓存目录 = 环境
	}
	哈希, err := 计算哈希(源文件)
	if err != nil {
		return
	}
	条目 := 缓存条目{
		Sha:   哈希,
		Mtime: time.Now(),
		Out:   输出,
		Tgt:   目标,
		Ts:    time.Now(),
	}
	目录 := filepath.Join(缓存目录, 目标)
	os.MkdirAll(目录, 0755)
	数据, _ := json.MarshalIndent(条目, "", "  ")
	os.WriteFile(filepath.Join(目录, 哈希+".json"), 数据, 0644)
}

// 增量构建 是 `serica build --增量` 的核心逻辑。
// 返回 (输出路径, 是否命中缓存)。
func 增量构建(源文件 string, 目标 string, 输出 string) (string, bool) {
	缓存目录 := ".serica-cache"
	if 环境, ok := os.LookupEnv("SERICA_CACHE"); ok {
		缓存目录 = 环境
	}
	命中输出, 命中 := 查缓存(缓存目录, 源文件, 目标)
	return 命中输出, 命中
}

// 失效缓存 删除某目标的缓存（源文件修改后调用）。
func 失效缓存(缓存目录 string, 目标 string) {
	os.RemoveAll(filepath.Join(缓存目录, 目标))
}
