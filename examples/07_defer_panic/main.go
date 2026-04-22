// 第 7 节：defer / panic / recover
//
// 运行：go run ./examples/07_defer_panic
//
// 🎯 学完本节，你会理解：
//   - defer 的"挂号"机制和 LIFO 执行顺序
//   - panic 不是异常，是"程序员级"错误
//   - 为什么子 goroutine 必须自己 recover
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("===== 1. defer 基础：函数返回前执行 =====")
	deferBasic()

	fmt.Println("\n===== 2. defer 的 LIFO 顺序（后进先出） =====")
	deferOrder()

	fmt.Println("\n===== 3. defer 最常见用途：自动关闭资源 =====")
	deferCleanup()

	fmt.Println("\n===== 4. defer 第二常见用途：解锁 =====")
	deferUnlock()

	fmt.Println("\n===== 5. defer + recover 捕获 panic =====")
	safeCall()
	fmt.Println("✅ 程序继续往下走，没崩")

	fmt.Println("\n===== 6. ⚠️ panic 不跨 goroutine 传播 =====")
	demoGoroutinePanic()
	time.Sleep(100 * time.Millisecond)

	fmt.Println("\n===== 7. ⭐ SafeGo 工具函数（生产推荐） =====")
	demoSafeGo()
	time.Sleep(100 * time.Millisecond)

	fmt.Println("\n===== 8. ⚠️ defer 的参数在【注册时】就求值 =====")
	deferEvalTrap()

	fmt.Println("\n程序正常结束")
}

// ════════════════════════════════════════════════════════════════
// 1. defer 基础
// ════════════════════════════════════════════════════════════════

func deferBasic() {
	defer fmt.Println("  3. 我最后执行（defer 注册的）")
	fmt.Println("  1. 我先执行")
	fmt.Println("  2. 我再执行")
}

// ════════════════════════════════════════════════════════════════
// 2. defer LIFO（栈结构）
// ════════════════════════════════════════════════════════════════

func deferOrder() {
	defer fmt.Println("  defer A")
	defer fmt.Println("  defer B")
	defer fmt.Println("  defer C")
	fmt.Println("  函数体执行完")
	// 输出顺序：函数体 → C → B → A
}

// ════════════════════════════════════════════════════════════════
// 3. defer 关闭资源（最经典用途！）
// ════════════════════════════════════════════════════════════════

type FakeFile struct{ name string }

func (f *FakeFile) Close() error {
	fmt.Printf("  📂 文件 %s 已关闭\n", f.name)
	return nil
}

func openFakeFile(name string) (*FakeFile, error) {
	fmt.Printf("  📂 打开文件 %s\n", name)
	return &FakeFile{name: name}, nil
}

func deferCleanup() {
	f, err := openFakeFile("data.txt")
	if err != nil {
		return
	}
	defer f.Close() // ⭐ 不管下面怎么 return，文件一定关闭

	fmt.Println("  读取文件中...")
	// 假设这里有 10 个 return 分支，都不用担心忘记 Close
}

// ════════════════════════════════════════════════════════════════
// 4. defer 解锁
// ════════════════════════════════════════════════════════════════

var (
	mu      sync.Mutex
	balance = 100
)

func deferUnlock() {
	mu.Lock()
	defer mu.Unlock() // 不管下面怎么退出都解锁

	balance += 50
	fmt.Println("  余额更新为:", balance)
}

// ════════════════════════════════════════════════════════════════
// 5. defer + recover
// ════════════════════════════════════════════════════════════════

func safeCall() {
	defer func() {
		// recover 必须在 defer 函数里直接调用！
		if r := recover(); r != nil {
			fmt.Printf("  🚨 接住 panic: %v\n", r)
		}
	}()

	dangerous()
	fmt.Println("  这行不会执行（被 panic 跳过）")
}

func dangerous() {
	panic("出大事了！")
}

// ════════════════════════════════════════════════════════════════
// 6. panic 不跨 goroutine
// ════════════════════════════════════════════════════════════════

func demoGoroutinePanic() {
	// ⚠️ 注意：这个示例为了演示效果，子 goroutine 加了 recover
	// 否则真的会让进程崩溃，整个 main 都跑不完
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  子 goroutine 接住自己的 panic: %v\n", r)
			}
		}()
		panic("子 goroutine 的 panic")
	}()
}

// ════════════════════════════════════════════════════════════════
// 7. SafeGo —— 生产推荐的 goroutine 启动方式
// ════════════════════════════════════════════════════════════════

// SafeGo 是 go 的安全版本，自动捕获 panic
// 真实项目应该放到 pkg/safe/go.go 里
func SafeGo(name string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  [SafeGo] %s panic: %v\n", name, r)
			}
		}()
		fn()
	}()
}

func demoSafeGo() {
	SafeGo("background-task-1", func() {
		fmt.Println("  ✅ 任务 1 正常运行")
	})

	SafeGo("background-task-2", func() {
		panic("任务 2 故意 panic")
	})
}

// ════════════════════════════════════════════════════════════════
// 8. ⚠️ defer 的参数求值时机（常见坑）
// ════════════════════════════════════════════════════════════════

func deferEvalTrap() {
	x := 1
	defer fmt.Println("  defer 时 x =", x) // x 在这一刻就被求值为 1
	x = 100
	fmt.Println("  当前 x =", x)
	// 输出：
	//   当前 x = 100
	//   defer 时 x = 1   ← 注意！不是 100
}

// ════════════════════════════════════════════════════════════════
// 🌟 前端 vs Go 速查
// ════════════════════════════════════════════════════════════════
//
//   场景             JS                              Go
//   ──────────────  ──────────────────────────────  ──────────────────────────────
//   清理资源         try { ... } finally { ... }     defer cleanup()
//   抛错             throw new Error()                panic("...")
//   接错             try/catch                       defer recover()
//   异步任务异常     async/await + try/catch         go func + defer recover
//
// ════════════════════════════════════════════════════════════════
// 🔑 何时用 panic vs error？
// ════════════════════════════════════════════════════════════════
//
//   error（99%）                     panic（1%）
//   ──────────────────────────────   ──────────────────────────────
//   用户输入错误                     启动配置缺失（启不来比带病强）
//   数据库连接失败                   程序员 bug（数组越界、空指针）
//   业务规则不通过                   不可恢复的内部错误
//   第三方 API 失败                  init() 失败
//
// ════════════════════════════════════════════════════════════════
// 📋 生产铁律
// ════════════════════════════════════════════════════════════════
//
// 1. 每个 go func() 都要 defer recover（用 SafeGo 封装）
// 2. HTTP 框架必须有 Recovery 中间件（Gin 提供 gin.Recovery()）
// 3. 资源（文件、连接、锁）一打开就立刻 defer Close/Unlock
// 4. defer 注册时机要谨慎（参数立即求值！）
