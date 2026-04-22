// 第 9 节：goroutine / channel / select / context
//
// 运行：go run ./examples/09_goroutine
//
// 🎯 学完本节，你会理解：
//   - goroutine 怎么用
//   - channel 是 goroutine 之间通信的管道
//   - sync.WaitGroup / sync.Mutex 怎么用
//   - select 多路等待
//   - context 跨 goroutine 传递取消信号（生产必备！）
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("===== 1. 启动 goroutine（go 关键字） =====")
	demoBasic()

	fmt.Println("\n===== 2. WaitGroup：等所有 goroutine 完成 =====")
	demoWaitGroup()

	fmt.Println("\n===== 3. Mutex：保护共享变量 =====")
	demoMutex()

	fmt.Println("\n===== 4. channel 基础 =====")
	demoChannelBasic()

	fmt.Println("\n===== 5. 缓冲 channel =====")
	demoBufferedChannel()

	fmt.Println("\n===== 6. 用 channel 关闭信号 =====")
	demoChannelDone()

	fmt.Println("\n===== 7. select 多路等待 =====")
	demoSelect()

	fmt.Println("\n===== 8. ⭐ context 超时控制（生产必备） =====")
	demoContext()

	fmt.Println("\n===== 9. 实战：worker pool =====")
	demoWorkerPool()
}

// ════════════════════════════════════════════════════════════════
// 1. 启动 goroutine
// ════════════════════════════════════════════════════════════════

func demoBasic() {
	go func() {
		fmt.Println("  我是 goroutine")
	}()
	// ⚠️ 主 goroutine 不等就退出了，子 goroutine 来不及执行
	time.Sleep(100 * time.Millisecond)
}

// ════════════════════════════════════════════════════════════════
// 2. WaitGroup：解决"等待所有 goroutine 完成"
// ════════════════════════════════════════════════════════════════

func demoWaitGroup() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1) // ⭐ 在 goroutine 外 +1
		go func(id int) {
			defer wg.Done() // ⭐ defer 保证一定 -1
			time.Sleep(time.Duration(id) * 100 * time.Millisecond)
			fmt.Printf("  worker %d 完成\n", id)
		}(i) // ⚠️ 注意：把 i 作为参数传进去，避免闭包陷阱
	}

	wg.Wait() // 阻塞直到所有 worker 完成
	fmt.Println("  ✅ 所有 worker 完成")
}

// ════════════════════════════════════════════════════════════════
// 3. Mutex：保护共享变量（防止竞态条件）
// ════════════════════════════════════════════════════════════════

func demoMutex() {
	var (
		mu      sync.Mutex
		counter int
		wg      sync.WaitGroup
	)

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()         // 加锁
			defer mu.Unlock() // defer 解锁
			counter++         // 临界区
		}()
	}

	wg.Wait()
	fmt.Printf("  counter = %d (期望 1000)\n", counter)
	// 如果不加锁，结果会小于 1000（竞态条件）
}

// ════════════════════════════════════════════════════════════════
// 4. channel 基础：goroutine 之间的"管道"
// ════════════════════════════════════════════════════════════════

func demoChannelBasic() {
	ch := make(chan int) // 无缓冲 channel

	go func() {
		ch <- 42 // 发送（阻塞，直到有人接收）
	}()

	v := <-ch // 接收（阻塞，直到有人发送）
	fmt.Println("  收到:", v)
}

// ════════════════════════════════════════════════════════════════
// 5. 缓冲 channel
// ════════════════════════════════════════════════════════════════

func demoBufferedChannel() {
	ch := make(chan int, 3) // 缓冲容量 3

	// 不阻塞，直接放进去
	ch <- 1
	ch <- 2
	ch <- 3
	// ch <- 4  ← 这里就会阻塞了（缓冲满）

	close(ch) // 关闭后，range 才会自然结束

	for v := range ch {
		fmt.Println("  收到:", v)
	}
}

// ════════════════════════════════════════════════════════════════
// 6. 用 channel 传递"完成信号"
// ════════════════════════════════════════════════════════════════

func demoChannelDone() {
	done := make(chan struct{}) // struct{} 不占内存，常用作信号

	go func() {
		fmt.Println("  worker 开始干活")
		time.Sleep(200 * time.Millisecond)
		fmt.Println("  worker 干完了")
		done <- struct{}{} // 发送完成信号
	}()

	<-done // 阻塞等待
	fmt.Println("  ✅ 主流程继续")
}

// ════════════════════════════════════════════════════════════════
// 7. select 多路等待
// ════════════════════════════════════════════════════════════════

func demoSelect() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "来自 ch1"
	}()
	go func() {
		time.Sleep(50 * time.Millisecond)
		ch2 <- "来自 ch2"
	}()

	// select 等待任意一个 channel 就绪
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("  ", msg)
		case msg := <-ch2:
			fmt.Println("  ", msg)
		case <-time.After(time.Second):
			fmt.Println("  超时")
		}
	}
}

// ════════════════════════════════════════════════════════════════
// 8. ⭐ context：跨 goroutine 传递"取消信号"
// ════════════════════════════════════════════════════════════════
//
// 实际项目中，每个 HTTP 请求的 handler 都会拿到一个 ctx：
//   func Handler(c *gin.Context) {
//       ctx := c.Request.Context()  ← 自动带超时和取消
//       data, err := db.QueryWithContext(ctx, ...)
//   }
//
// 客户端断开连接时，ctx.Done() 会立刻触发，下游能感知

func demoContext() {
	// 创建一个 200ms 超时的 ctx
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel() // ⭐ 必须 defer cancel，避免泄漏

	result := make(chan string, 1)

	go slowOperation(ctx, result)

	select {
	case r := <-result:
		fmt.Println("  ✅ 完成:", r)
	case <-ctx.Done():
		fmt.Println("  ⏰ 超时!", ctx.Err())
	}
}

// 模拟一个慢操作（比如查数据库）
func slowOperation(ctx context.Context, result chan<- string) {
	select {
	case <-time.After(500 * time.Millisecond): // 假设要 500ms 才能完成
		result <- "数据"
	case <-ctx.Done():
		fmt.Println("  慢操作收到取消信号，立刻返回")
	}
}

// ════════════════════════════════════════════════════════════════
// 9. 实战：Worker Pool
// ════════════════════════════════════════════════════════════════

func demoWorkerPool() {
	const numWorkers = 3
	const numTasks = 10

	tasks := make(chan int, numTasks)
	results := make(chan int, numTasks)

	// 启动 3 个 worker
	var wg sync.WaitGroup
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, tasks, results, &wg)
	}

	// 投递 10 个任务
	for t := 1; t <= numTasks; t++ {
		tasks <- t
	}
	close(tasks) // ⭐ 关闭任务队列，worker 处理完就退出

	// 单独 goroutine 等所有 worker 退出后关闭 results
	go func() {
		wg.Wait()
		close(results)
	}()

	// 主流程读取结果
	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Printf("  ✅ 总和: %d\n", sum)
}

func worker(id int, tasks <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for t := range tasks {
		fmt.Printf("  worker %d 处理任务 %d\n", id, t)
		time.Sleep(50 * time.Millisecond)
		results <- t * t
	}
}

// ════════════════════════════════════════════════════════════════
// 🌟 核心概念速查
// ════════════════════════════════════════════════════════════════
//
//   语法                            作用
//   ─────────────────────────────  ──────────────────────────────
//   go func() {}()                  启动 goroutine
//   ch := make(chan T)              创建无缓冲 channel
//   ch := make(chan T, n)           创建缓冲 channel
//   ch <- v                         发送
//   v := <-ch                       接收
//   close(ch)                       关闭 channel
//   for v := range ch               遍历直到 channel 关闭
//   select { case ... }             多路等待
//
// ════════════════════════════════════════════════════════════════
// 🔑 channel 方向限定
// ════════════════════════════════════════════════════════════════
//
//   chan T          双向：能收能发
//   chan<- T        只能发
//   <-chan T        只能收
//
// 函数参数限定方向，提高代码安全性：
//   func produce(out chan<- int) { out <- 42 }
//   func consume(in <-chan int) { fmt.Println(<-in) }
//
// ════════════════════════════════════════════════════════════════
// 📋 生产铁律
// ════════════════════════════════════════════════════════════════
//
// 1. 每个 go func() 都用 SafeGo（带 recover）
// 2. 每个 ctx 都要 defer cancel()，防止泄漏
// 3. 共享变量要么用 Mutex，要么用 channel（"通信代替共享内存"）
// 4. channel 只能由【发送方】关闭，且只关闭一次
// 5. 长时间运行的循环要监听 ctx.Done() 支持取消
