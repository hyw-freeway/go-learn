// 第 4 节：指针（前端转 Go 最重要的概念！）
//
// 运行：go run ./examples/04_pointer
//
// 🎯 学完本节，你会理解：
//   - 为什么 Gin handler 永远是 c *gin.Context（带 *）
//   - 为什么 GORM 查询返回 (*User, error) 不是 (User, error)
//   - 为什么有些方法签名是 (u *User)，有些是 (u User)
package main

import "fmt"

func main() {
	fmt.Println("===== 1. 指针是什么？ =====")
	// 类比："变量"是一个房间，"指针"是房间的门牌号
	x := 42
	p := &x // & 取地址，p 是指向 x 的指针
	fmt.Printf("x 的值: %d\n", x)
	fmt.Printf("x 的地址: %p\n", &x)
	fmt.Printf("p 的值（就是 x 的地址）: %p\n", p)
	fmt.Printf("p 指向的值（解引用）: %d\n", *p)

	fmt.Println("\n===== 2. 通过指针修改原变量 =====")
	*p = 100 // 通过门牌号 p 改房间里的东西
	fmt.Println("现在 x =", x) // 100

	fmt.Println("\n===== 3. ⚠️ Go 默认传值！ =====")
	// JS 习惯：对象天然按引用传，函数里改外面也变
	// Go 默认：所有参数都是【复制】！
	a := 10
	addOneByValue(a)
	fmt.Println("传值后 a =", a) // 还是 10，没变！

	addOneByPointer(&a)
	fmt.Println("传指针后 a =", a) // 11，变了

	fmt.Println("\n===== 4. 结构体传值 vs 传指针 =====")
	person := Person{Name: "Alice", Age: 25}

	growUpByValue(person)
	fmt.Println("传值后:", person) // Age 还是 25

	growUpByPointer(&person)
	fmt.Println("传指针后:", person) // Age 变成 26

	fmt.Println("\n===== 5. 指针的零值是 nil =====")
	var pp *int // 没初始化
	fmt.Println("nil 指针:", pp)
	if pp == nil {
		fmt.Println("⚠️ 不能解引用 nil 指针，会 panic")
		// fmt.Println(*pp)  ← 解开就崩
	}

	fmt.Println("\n===== 6. new() 创建零值的指针 =====")
	q := new(int) // 等价于 var x int; q := &x
	fmt.Println("*q =", *q) // 0
	*q = 99
	fmt.Println("*q =", *q) // 99

	fmt.Println("\n===== 7. 何时用指针？决策表 =====")
	fmt.Println(`
	┌─────────────────────────────────────┬────────┐
	│ 场景                                │ 用法   │
	├─────────────────────────────────────┼────────┤
	│ 函数要修改原对象                    │ 用指针 │
	│ 结构体很大（>3-4 字段）             │ 用指针 │
	│ 涉及 nil（"可能没有这个值"）        │ 用指针 │
	│ 类型有 sync.Mutex 等不能复制的字段 │ 必须   │
	│ 小的基础类型 + 不修改               │ 传值   │
	└─────────────────────────────────────┴────────┘
	`)

	fmt.Println("\n===== 8. 实战：理解 Gin handler 为什么用 *gin.Context =====")
	// gin.Context 是个很大的结构体（包含 Request、Writer、参数、中间件状态等）
	// 如果传值，每次调用都要复制几百字节，性能差
	// 而且 Context 的状态需要在中间件链里"传递修改"，必须用指针
	fmt.Println("✅ func Health(c *gin.Context)  ← 永远带 *")
}

type Person struct {
	Name string
	Age  int
}

func addOneByValue(n int) {
	n++
	fmt.Println("  函数内 n =", n)
}

func addOneByPointer(p *int) {
	*p++ // 通过指针修改原变量
	fmt.Println("  函数内 *p =", *p)
}

func growUpByValue(p Person) {
	p.Age++
	fmt.Println("  函数内（值）:", p)
}

func growUpByPointer(p *Person) {
	p.Age++ // ✨ Go 自动帮你解引用，不用写 (*p).Age++
	fmt.Println("  函数内（指针）:", p)
}

// ════════════════════════════════════════════════════════════════
// 🌟 前端 vs Go 速查
// ════════════════════════════════════════════════════════════════
//
//   操作                    JS                          Go
//   ─────────────────────  ──────────────────────────  ──────────────────
//   传对象修改外部           function f(obj){obj.x=1}    func f(p *T){p.X=1}
//   函数返回大对象          return obj                  return &obj
//   "可能没有"的值          let x = null                var p *T  // nil
//   按值复制（罕见）         {...obj}                    obj := *p
//
// ════════════════════════════════════════════════════════════════
// 🔑 核心要点（背下来）
// ════════════════════════════════════════════════════════════════
//
//   语法    含义
//   ─────  ──────────────────────────────────────────
//   &x     取 x 的地址，得到指针
//   *p     解引用 p，拿到 p 指向的值
//   *T     "指向 T 的指针"类型
//   nil    指针的零值（没指向任何东西）
//
// ════════════════════════════════════════════════════════════════
// ⚠️ 常见踩坑
// ════════════════════════════════════════════════════════════════
//
// 1. 解引用 nil 指针 → panic（生产事故第一杀手）
//    防御写法：if p != nil { *p }
//
// 2. 函数里给【值参数】重新赋值，外面不变（这是值传递）
//    func f(s []int) { s = append(s, 1) }  // 外面 s 不变
//    要修改原切片就传 *[]int 或者 return 新切片
//
// 3. range 循环里取地址有坑（Go 1.22 之前）
//    for _, v := range items {
//        ptrs = append(ptrs, &v)  // 1.22 之前所有指针指向同一个 v！
//    }
//    Go 1.22 修复了这个问题
