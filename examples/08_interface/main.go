// 第 8 节：接口（interface）—— Go 的灵魂
//
// 运行：go run ./examples/08_interface
//
// 🎯 学完本节，你会理解：
//   - 为什么 Go 接口是"鸭子类型"，比 TS interface 更灵活
//   - 标准库的明星接口 io.Reader / io.Writer / error / fmt.Stringer
//   - 空接口 interface{} / any 是什么
//   - 类型断言 v.(string) 怎么用
package main

import (
	"fmt"
)

// ════════════════════════════════════════════════════════════════
// 1. 接口定义 —— 只有方法签名
// ════════════════════════════════════════════════════════════════

// Animal 接口：要求实现 Sound() 和 Name() 方法
type Animal interface {
	Sound() string
	Name() string
}

// ════════════════════════════════════════════════════════════════
// 2. 隐式实现 —— Go 不需要 implements 关键字！
// ════════════════════════════════════════════════════════════════
//
// 类比 TypeScript：
//   interface Animal { sound(): string; name(): string }
//   class Dog implements Animal { ... }   ← 必须显式 implements
//
// Go：
//   只要 Dog 有 Sound() 和 Name() 方法，就【自动】实现了 Animal 接口
//   编译器在用到时检查，不用任何声明

type Dog struct{ name string }

func (d Dog) Sound() string { return "汪汪" }
func (d Dog) Name() string  { return d.name }

type Cat struct{ name string }

func (c Cat) Sound() string { return "喵喵" }
func (c Cat) Name() string  { return c.name }

// describe 接收任何 Animal，多态！
func describe(a Animal) {
	fmt.Printf("  %s 叫了一声: %s\n", a.Name(), a.Sound())
}

func main() {
	fmt.Println("===== 1. 多态：用接口接收不同类型 =====")
	describe(Dog{name: "旺财"})
	describe(Cat{name: "咪咪"})

	fmt.Println("\n===== 2. 标准库明星接口：fmt.Stringer =====")
	demoStringer()

	fmt.Println("\n===== 3. 标准库明星接口：error =====")
	demoErrorInterface()

	fmt.Println("\n===== 4. 空接口 interface{} / any（== TS 的 any/unknown） =====")
	demoAny()

	fmt.Println("\n===== 5. 类型断言 v.(T) =====")
	demoTypeAssert()

	fmt.Println("\n===== 6. 类型 switch =====")
	demoTypeSwitch()

	fmt.Println("\n===== 7. 实战：依赖倒置（面向接口编程） =====")
	demoDIP()
}

// ════════════════════════════════════════════════════════════════
// fmt.Stringer 接口：定义"如何打印自己"
// ════════════════════════════════════════════════════════════════
//
// type Stringer interface {
//     String() string
// }
//
// 实现了 String() 方法，fmt.Println 会自动调用

type Product struct {
	ID   int
	Name string
}

func (p Product) String() string {
	return fmt.Sprintf("Product#%d(%s)", p.ID, p.Name)
}

func demoStringer() {
	p := Product{ID: 1, Name: "iPhone"}
	fmt.Println("  自动调用 String():", p)
}

// ════════════════════════════════════════════════════════════════
// error 接口（你已经在第 6 节用过）
// ════════════════════════════════════════════════════════════════
//
// type error interface {
//     Error() string
// }

type MyError struct {
	Code int
	Msg  string
}

func (e *MyError) Error() string {
	return fmt.Sprintf("[%d] %s", e.Code, e.Msg)
}

func demoErrorInterface() {
	var err error = &MyError{Code: 404, Msg: "not found"}
	fmt.Println("  错误:", err)
}

// ════════════════════════════════════════════════════════════════
// 空接口 interface{} / any
// ════════════════════════════════════════════════════════════════
//
// interface{} = 没有任何方法要求 = 任何类型都满足
// Go 1.18 引入了 any 作为 interface{} 的别名（更短）

func demoAny() {
	var x any
	x = 42
	fmt.Println("  x 可以是 int:", x)
	x = "hello"
	fmt.Println("  x 也可以是 string:", x)
	x = []int{1, 2, 3}
	fmt.Println("  x 还可以是切片:", x)

	printAnything(42)
	printAnything("hello")
	printAnything(true)
}

func printAnything(v any) {
	fmt.Printf("  类型=%T 值=%v\n", v, v)
}

// ════════════════════════════════════════════════════════════════
// 类型断言：从 any 拿回原始类型
// ════════════════════════════════════════════════════════════════
//
// 语法：v.(T)
//   - v 必须是接口类型（包括 any）
//   - 转成功返回值；失败 panic
//   - 用"逗号 ok"形式安全：v, ok := x.(T)

func demoTypeAssert() {
	var x any = "hello world"

	// 危险写法：失败会 panic
	s := x.(string)
	fmt.Println("  字符串长度:", len(s))

	// 安全写法
	if n, ok := x.(int); ok {
		fmt.Println("  是 int:", n)
	} else {
		fmt.Println("  不是 int，安全跳过")
	}
}

// ════════════════════════════════════════════════════════════════
// 类型 switch：同时判断多种类型
// ════════════════════════════════════════════════════════════════

func demoTypeSwitch() {
	for _, v := range []any{42, "hello", true, 3.14, []int{1, 2}} {
		describeType(v)
	}
}

func describeType(v any) {
	switch x := v.(type) {
	case int:
		fmt.Printf("  int: %d (平方=%d)\n", x, x*x)
	case string:
		fmt.Printf("  string: %q (长度=%d)\n", x, len(x))
	case bool:
		fmt.Printf("  bool: %t\n", x)
	case float64:
		fmt.Printf("  float: %.2f\n", x)
	default:
		fmt.Printf("  其他类型 %T: %v\n", x, x)
	}
}

// ════════════════════════════════════════════════════════════════
// 实战：依赖倒置 —— 接口让代码可测试 / 可替换
// ════════════════════════════════════════════════════════════════

// Notifier 接口：抽象"通知"行为
type Notifier interface {
	Notify(msg string) error
}

// 实现 1：邮件通知
type EmailNotifier struct{}

func (e EmailNotifier) Notify(msg string) error {
	fmt.Printf("  📧 邮件发送: %s\n", msg)
	return nil
}

// 实现 2：短信通知
type SmsNotifier struct{}

func (s SmsNotifier) Notify(msg string) error {
	fmt.Printf("  📱 短信发送: %s\n", msg)
	return nil
}

// 实现 3：测试用 mock
type MockNotifier struct {
	Sent []string
}

func (m *MockNotifier) Notify(msg string) error {
	m.Sent = append(m.Sent, msg)
	return nil
}

// 业务函数 OrderService 依赖 Notifier 接口，不依赖具体实现
type OrderService struct {
	notifier Notifier
}

func (s OrderService) PlaceOrder(item string) {
	fmt.Printf("  📦 下单: %s\n", item)
	s.notifier.Notify(fmt.Sprintf("您的订单 %s 已下单成功", item))
}

func demoDIP() {
	// 生产环境：用邮件
	svc := OrderService{notifier: EmailNotifier{}}
	svc.PlaceOrder("iPhone")

	// 切换：用短信
	svc = OrderService{notifier: SmsNotifier{}}
	svc.PlaceOrder("AirPods")

	// 单元测试：用 mock，断言发送内容
	mock := &MockNotifier{}
	svc = OrderService{notifier: mock}
	svc.PlaceOrder("MacBook")
	fmt.Println("  ✅ Mock 收到的消息:", mock.Sent)

	fmt.Println(`
	🌟 这就是【面向接口编程】的力量：
	  - 业务代码不依赖具体实现，只依赖接口
	  - 想换通知方式，新建一个实现 Notifier 的类型即可
	  - 单元测试用 mock，不依赖外部服务
	`)
}

// ════════════════════════════════════════════════════════════════
// 🌟 前端 vs Go 速查
// ════════════════════════════════════════════════════════════════
//
//   场景             TypeScript                       Go
//   ──────────────  ──────────────────────────────   ──────────────────────────────
//   定义接口         interface Animal { ... }          type Animal interface { ... }
//   实现接口         class Dog implements Animal {}   只要方法签名匹配自动实现
//   any 类型         any / unknown                     interface{} / any
//   类型守卫         typeof v === 'string'             v, ok := x.(string)
//   类型 switch      switch (typeof v)                 switch x := v.(type)
//
// ════════════════════════════════════════════════════════════════
// 🔑 Go 接口的核心特点
// ════════════════════════════════════════════════════════════════
//
// 1. 隐式实现：方法签名匹配即可，不需要 implements
// 2. 接口很小：标准库平均接口只有 1-2 个方法（io.Reader 只有 Read）
// 3. "需要时再定义"：先有具体类型，再抽象出接口
// 4. 接口归调用方所有，不归实现方
//
// ════════════════════════════════════════════════════════════════
// ⚠️ 常见踩坑
// ════════════════════════════════════════════════════════════════
//
// 1. 接口的 nil 陷阱：
//    var err error
//    err = (*MyError)(nil)
//    if err != nil { ... }  ← 这里居然为 true！因为接口包含类型信息
//
// 2. 用 any 太多 = 失去类型安全（除非确实必要）
// 3. 类型断言失败要么 panic 要么用 ok 模式
