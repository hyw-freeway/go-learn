// 第 10 节：包（package）与 import
//
// 运行：go run ./examples/10_package
//
// 🎯 学完本节，你会理解：
//   - 一个目录 = 一个 package（不是一个文件）
//   - 大小写控制可见性
//   - import 路径 = module 名 + 目录
//   - init() 函数自动执行
package main

import (
	"fmt"

	// 导入本目录下的 greeter 子包
	// 完整路径 = 项目 module 名（github.com/ai-learn/backend） + 目录路径
	"github.com/ai-learn/backend/examples/10_package/greeter"
)

func main() {
	fmt.Println("===== 1. 调用其他包的导出函数 =====")
	// 大写开头的函数才能被外部调用
	msg := greeter.SayHello("Alice")
	fmt.Println(msg)

	fmt.Println("\n===== 2. 大写 vs 小写 =====")
	// greeter.sayHello("Bob")  ← ❌ 小写，外部不可见，编译报错

	fmt.Println("\n===== 3. 使用包级变量 =====")
	fmt.Println("默认问候语:", greeter.DefaultGreeting)

	fmt.Println("\n===== 4. 调用结构体类型 =====")
	g := greeter.NewGreeter("Hi")
	fmt.Println(g.Greet("Charlie"))
}

// ════════════════════════════════════════════════════════════════
// 🌟 包管理速查
// ════════════════════════════════════════════════════════════════
//
//   概念                  说明
//   ─────────────────────  ──────────────────────────────────────────────────
//   package main           可执行程序入口（含 main 函数）
//   package xxx            库包（被别人 import）
//   一个目录一个 package    同目录下所有 .go 文件必须 package 名相同
//   首字母大写              导出（外部可见）
//   首字母小写              包内私有
//   import "..."            导入路径 = module 名 + 目录路径
//   import _ "..."          只执行 init()，不使用包内符号（常见于 driver 注册）
//   import x "..."          起别名
//
// ════════════════════════════════════════════════════════════════
// 🌟 init() 函数
// ════════════════════════════════════════════════════════════════
//
// 每个包可以有 0 或多个 init() 函数
// 在 main 之前自动执行，常用于：
//   - 注册驱动（database/sql、image 解码器）
//   - 初始化包级变量
//
// 看 greeter/greeter.go 里的 init()，启动时会先打印
//
// ════════════════════════════════════════════════════════════════
// 📂 你已经在用的标准库包
// ════════════════════════════════════════════════════════════════
//
//   fmt              格式化输出（Printf / Println / Errorf）
//   strings          字符串操作（HasPrefix / Split / Replace）
//   strconv          字符串和基础类型互转（Atoi / Itoa）
//   time             时间和定时器（Sleep / Now / Duration）
//   os               操作系统接口（Open / Getenv / Args）
//   io               IO 抽象（Reader / Writer）
//   net/http         HTTP 客户端和服务端
//   encoding/json    JSON 编解码
//   errors           错误处理（New / Is / As）
//   sync             并发原语（Mutex / WaitGroup / Once）
//   context          上下文（取消 / 超时）
//   log              日志输出
