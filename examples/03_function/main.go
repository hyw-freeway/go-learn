// 第 3 节：函数与多返回值
//
// 运行：go run ./examples/03_function
package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	fmt.Println("===== 1. 基础函数 =====")
	// 函数签名：func 名字(参数) 返回值类型 { ... }
	fmt.Println(add(3, 5))

	fmt.Println("\n===== 2. 多个同类型参数可以合并 =====")
	// func add(a, b int) int  ←  a 和 b 都是 int
	fmt.Println(addThree(1, 2, 3))

	fmt.Println("\n===== 3. 多返回值（Go 标志性特性） =====")
	// JS 想返回多个值：return [a, b] 或 return {a, b}
	// Go：直接 return a, b
	q, r := divmod(17, 5)
	fmt.Printf("17 ÷ 5 = %d ... %d\n", q, r)

	fmt.Println("\n===== 4. 返回值 + error（最常见模式） =====")
	// 社区约定：error 永远是最后一个返回值
	if result, err := safeDivide(10, 0); err != nil {
		fmt.Println("出错了:", err)
	} else {
		fmt.Println("结果:", result)
	}

	if result, err := safeDivide(10, 2); err != nil {
		fmt.Println("出错了:", err)
	} else {
		fmt.Println("结果:", result)
	}

	fmt.Println("\n===== 5. 命名返回值（少用但要看得懂） =====")
	// 在返回值列表里直接命名变量，函数体里能直接用，return 时不用写名字
	fmt.Println(parseUserId("user_42"))

	fmt.Println("\n===== 6. 可变参数（== JS 的 ...args） =====")
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum(1, 2, 3, 4, 5, 6))

	// 把切片"展开"传入
	nums := []int{10, 20, 30}
	fmt.Println(sum(nums...)) // ⚠️ 注意 nums...

	fmt.Println("\n===== 7. 函数也是值（一等公民） =====")
	// 可以赋值给变量、作为参数传递、作为返回值
	var op func(int, int) int = add
	fmt.Println(op(100, 200))

	// 用函数作为参数（== JS 的 callback / 高阶函数）
	apply(5, 3, add)
	apply(5, 3, func(a, b int) int { return a * b })

	fmt.Println("\n===== 8. 闭包（== JS 闭包） =====")
	counter := makeCounter()
	fmt.Println(counter()) // 1
	fmt.Println(counter()) // 2
	fmt.Println(counter()) // 3

	fmt.Println("\n===== 9. 匿名函数立即调用（IIFE） =====")
	result := func(x int) int { return x * x }(10)
	fmt.Println("10²=", result)
}

// 普通函数
func add(a int, b int) int {
	return a + b
}

// 多个同类型参数合并
func addThree(a, b, c int) int {
	return a + b + c
}

// 多返回值
func divmod(a, b int) (int, int) {
	return a / b, a % b
}

// 多返回值 + error
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为 0")
	}
	return a / b, nil
}

// 命名返回值（result 和 err 已经是声明好的变量）
func parseUserId(s string) (result string, err error) {
	if !strings.HasPrefix(s, "user_") {
		err = errors.New("格式错误")
		return // 直接 return，自动返回 result 和 err
	}
	result = strings.TrimPrefix(s, "user_")
	return
}

// 可变参数
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// 函数作为参数
func apply(a, b int, op func(int, int) int) {
	fmt.Printf("apply: %d 和 %d → %d\n", a, b, op(a, b))
}

// 闭包：返回一个"记住" count 的函数
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// ════════════════════════════════════════════════════════════════
// 🌟 前端 vs Go 速查
// ════════════════════════════════════════════════════════════════
//
//   JS                                  Go
//   ──────────────────────────────────  ────────────────────────────────
//   function add(a, b) { return a+b }   func add(a, b int) int { ... }
//   const f = (a, b) => a + b           f := func(a, b int) int { return a+b }
//   function f(...nums) {}              func f(nums ...int) {}
//   f(...arr)                           f(arr...)
//   return [a, b]                       return a, b
//   try/catch                           if err != nil { ... }
//
// ════════════════════════════════════════════════════════════════
// ⚠️ 常见踩坑
// ════════════════════════════════════════════════════════════════
//
// 1. 返回值类型必须显式声明
// 2. 多返回值必须用 ( ) 包裹：func f() (int, error)
// 3. 命名返回值的 return 可以"裸 return"，但代码长了不推荐
// 4. 可变参数 ...T 必须是最后一个参数
// 5. 没有默认参数和函数重载（用多个函数名或可变参数模拟）
