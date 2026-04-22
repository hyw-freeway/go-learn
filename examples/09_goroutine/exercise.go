package main

// ════════════════════════════════════════════════════════════════
// 📝 练习题（实战 + 填空）
// ════════════════════════════════════════════════════════════════
//
// 实现一个并发的"批量 URL 健康检查"工具。

import (
	"fmt"
	"sync"
	"time"
)

// 模拟 HTTP 请求（你不用真发请求，假装就好）
func fakeHTTPGet(url string) (int, error) {
	// 模拟随机耗时 50-200ms
	time.Sleep(time.Duration(50+len(url)*5) * time.Millisecond)
	if url == "https://broken.com" {
		return 500, fmt.Errorf("server error")
	}
	return 200, nil
}

type CheckResult struct {
	URL    string
	Status int
	Err    error
}

// ─────────────────────────────────────────
// TODO 1: 实现 checkAll —— 并发检查所有 URL
// 要求：
//   - 用 goroutine 并发请求所有 URL
//   - 用 WaitGroup 等所有完成
//   - 返回每个 URL 的检查结果（顺序无所谓）
// ─────────────────────────────────────────
func checkAll(urls []string) []CheckResult {
	results := make([]CheckResult, 0, len(urls))
	var mu sync.Mutex // 保护 results 的并发写入
	var wg sync.WaitGroup

	for _, url := range urls {
		// TODO 1.1: wg.Add(1)
		// TODO 1.2: 启动 goroutine
		//   - 在 goroutine 里 defer wg.Done()
		//   - 调用 fakeHTTPGet
		//   - 加锁后 append 结果到 results
		//   - 用 mu.Lock() / defer mu.Unlock()
		_ = url
	}

	// 你实现完后，删掉下面三行 "占位符"
	mu.Lock()
	mu.Unlock()
	wg.Wait() // 防止 wg 未使用编译错误

	// TODO 1.3: 等所有 goroutine 完成
	// _____________

	return results
}

// ─────────────────────────────────────────
// TODO 2: 用 channel 重写 checkAll（更地道的 Go 写法）
// 要求：
//   - 启动 N 个 goroutine 把结果发到 channel
//   - 主流程从 channel 收 N 次结果
//   - 不需要 Mutex（"通信代替共享内存"）
// ─────────────────────────────────────────
func checkAllByChannel(urls []string) []CheckResult {
	ch := make(chan CheckResult, len(urls))
	_ = ch // 你实现后删掉这一行

	for _, url := range urls {
		// TODO 2.1: 启动 goroutine
		//   - 调用 fakeHTTPGet
		//   - 把结果发到 ch
		_ = url
	}

	results := make([]CheckResult, 0, len(urls))
	// TODO 2.2: 从 ch 收 len(urls) 次结果
	// _____________

	return results
}

func doExercise() {
	fmt.Println("\n===== 📝 并发实战 =====")

	urls := []string{
		"https://google.com",
		"https://github.com",
		"https://example.com",
		"https://broken.com",
	}

	fmt.Println("--- 方式 1：WaitGroup + Mutex ---")
	start := time.Now()
	results := checkAll(urls)
	fmt.Printf("耗时: %v\n", time.Since(start))
	for _, r := range results {
		fmt.Printf("  %s -> %d (err=%v)\n", r.URL, r.Status, r.Err)
	}

	fmt.Println("\n--- 方式 2：channel ---")
	start = time.Now()
	results = checkAllByChannel(urls)
	fmt.Printf("耗时: %v\n", time.Since(start))
	for _, r := range results {
		fmt.Printf("  %s -> %d (err=%v)\n", r.URL, r.Status, r.Err)
	}
}

// ════════════════════════════════════════════════════════════════
// 期望表现：
// ════════════════════════════════════════════════════════════════
//
// - 4 个 URL 并发检查，总耗时 ≈ 最慢那个 URL 的耗时（不是相加）
// - 两种方式输出相同（顺序可能不同）
//
// ════════════════════════════════════════════════════════════════
// 🤔 思考题
// ════════════════════════════════════════════════════════════════
//
// Q1: 如果不用 Mutex，多个 goroutine 同时 append results 会怎样？
//     提示：append 不是原子操作，可能丢数据或 panic
//
// Q2: 方式 2 用了多大的缓冲？为什么这么定？
//     提示：缓冲 = len(urls)，避免 goroutine 因发送阻塞
//
// Q3: 如何加超时？比如所有请求 5 秒内必须完成
//     提示：用 context.WithTimeout + select
