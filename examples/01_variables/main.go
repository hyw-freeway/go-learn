// 第 1 节：变量、类型、常量
//
// 运行：go run ./examples/01_variables
package main

import "fmt"

func main() {
	fmt.Println("===== 1. var 声明（显式类型） =====")
	// var 变量名 类型 = 值
	// 类比 JS：let x: number = 10
	var name string = "Alice"
	var age int = 25
	var height float64 = 1.65
	var isAdmin bool = false
	fmt.Println(name, age, height, isAdmin)

	fmt.Println("\n===== 2. var 声明（类型推断） =====")
	// 不写类型，Go 自动推断（== TS 的 let x = 10）
	var city = "Shenzhen"
	var year = 2026
	fmt.Println(city, year)

	fmt.Println("\n===== 3. 短变量声明 := （最常用） =====")
	// := 是 Go 的"声明并赋值"，等价于 var x = ...
	// 但只能在函数内部用，不能在包级别
	pi := 3.14
	greeting := "hello"
	fmt.Println(pi, greeting)

	fmt.Println("\n===== 4. 零值（zero value） =====")
	// 未初始化的变量都有"零值"，Go 不存在 undefined！
	// int → 0  float → 0.0  string → ""  bool → false  指针/slice/map → nil
	var i int
	var f float64
	var s string
	var b bool
	fmt.Printf("零值：i=%d f=%f s=%q b=%t\n", i, f, s, b)

	fmt.Println("\n===== 5. const 常量 =====")
	const Pi = 3.14159
	const MaxRetry = 3
	// const 不能用 := 声明，必须用 const
	fmt.Println(Pi, MaxRetry)

	fmt.Println("\n===== 6. 类型转换（Go 极其严格） =====")
	// JS 里：const x = 10 + 1.5 → 11.5（自动转换）
	// Go 里：int + float 直接编译报错！必须显式转换
	x := 10
	y := 1.5
	// 错误写法：result := x + y  // ❌ mismatched types
	result := float64(x) + y // ✅ 显式转 float64
	fmt.Println("result =", result)

	// 字符串和 int 互转
	num := 123
	str := fmt.Sprintf("%d", num) // int → string
	fmt.Println("string:", str)

	fmt.Println("\n===== 7. 多变量同时声明 =====")
	a, bb, c := 1, 2, 3
	fmt.Println(a, bb, c)

	// 经典用法：多返回值接收
	x2, y2 := swap(1, 2)
	fmt.Println("swap:", x2, y2)

	fmt.Println("\n===== 8. _ 空白标识符 =====")
	// _ 表示"我不要这个值"
	// Go 强制：声明的变量必须使用，否则编译错误
	_, only := swap(10, 20)
	fmt.Println("only:", only)
}

func swap(a, b int) (int, int) {
	return b, a
}

// ════════════════════════════════════════════════════════════════
// 🌟 前端 vs Go 速查
// ════════════════════════════════════════════════════════════════
//
//   JS/TS                          Go
//   ─────────────────────────────  ─────────────────────────────
//   let x = 10                     x := 10
//   let x: number = 10             var x int = 10
//   const PI = 3.14                const PI = 3.14
//   let x;  // undefined           var x int  // 0（零值）
//   String(123)                    fmt.Sprintf("%d", 123)
//   Number("123")                  strconv.Atoi("123")
//   const [a, b] = [1, 2]          a, b := 1, 2
//
// ════════════════════════════════════════════════════════════════
// ⚠️ 常见踩坑
// ════════════════════════════════════════════════════════════════
//
// 1. := 不能在函数外用（包级变量必须 var）
// 2. 声明了未使用 = 编译错误（用 _ 丢弃）
// 3. 类型不能隐式转换（int + float 必须显式）
// 4. 字符串只能用双引号 "" 或反引号 ``，不能用单引号 ''
//    （单引号 'A' 是字符 rune，不是字符串）
