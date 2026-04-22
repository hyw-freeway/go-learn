// Package greeter 提供问候语相关功能。
//
// 包文档惯例：第一行以 "Package 包名" 开头，写在 package 关键字上方。
// 这样 godoc 工具能自动提取生成文档。
package greeter

import "fmt"

// DefaultGreeting 是默认问候语。
// 大写开头 = 包外可访问。
var DefaultGreeting = "Hello"

// internalCount 是包内私有变量。
// 小写开头 = 只有 greeter 包内能访问。
var internalCount = 0

// init 函数会在包被首次 import 时自动执行。
// 一个包可以有多个 init，按文件出现顺序执行。
func init() {
	fmt.Println("  🚀 greeter 包初始化中...")
}

// SayHello 是导出函数（大写开头）
func SayHello(name string) string {
	internalCount++
	return fmt.Sprintf("%s, %s!", DefaultGreeting, name)
}

// sayHelloPrivate 是包内私有函数（小写开头）
func sayHelloPrivate(name string) string {
	return "private: " + name
}

// ════════════════════════════════════════════════════════════════
// 结构体类型
// ════════════════════════════════════════════════════════════════

// Greeter 是导出的结构体类型
type Greeter struct {
	prefix string // 小写 = 私有字段，外部不能直接访问
}

// NewGreeter 是工厂函数（约定 NewXxx）
// 返回 *Greeter 让外部能调用其方法
func NewGreeter(prefix string) *Greeter {
	return &Greeter{prefix: prefix}
}

// Greet 是 Greeter 的公开方法
func (g *Greeter) Greet(name string) string {
	return fmt.Sprintf("%s, %s!", g.prefix, name)
}
