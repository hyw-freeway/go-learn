package main

// ════════════════════════════════════════════════════════════════
// 📝 练习题（填空式）
// ════════════════════════════════════════════════════════════════
//
// 完成 3 个 TODO，体会 defer 的"清理"价值。

import "fmt"

// 模拟数据库连接
type DBConn struct {
	id int
}

func (c *DBConn) Query(sql string) ([]string, error) {
	if sql == "BAD SQL" {
		return nil, fmt.Errorf("SQL 语法错误")
	}
	return []string{"row1", "row2"}, nil
}

func (c *DBConn) Close() {
	fmt.Printf("  🔌 连接 #%d 已关闭\n", c.id)
}

func openDBConn() *DBConn {
	fmt.Println("  🔌 连接已打开 #1")
	return &DBConn{id: 1}
}

// ─────────────────────────────────────────
// TODO 1: 用 defer 保证连接关闭
// 即使中途返回错误，也要关闭连接
// ─────────────────────────────────────────
func queryUsers(sql string) ([]string, error) {
	conn := openDBConn()
	// TODO: 这里加一行 defer，保证 conn.Close() 一定被调用
	// _____________

	rows, err := conn.Query(sql)
	if err != nil {
		// 如果没有 defer，这里 return 前必须手动 conn.Close()
		// 有了 defer 就不用担心
		return nil, err
	}
	return rows, nil
}

// ─────────────────────────────────────────
// TODO 2: 写一个 SafeRun 工具函数
// 接收一个 func() 参数，调用它并捕获 panic
// 如果发生 panic，打印 "[SafeRun] 接住 panic: xxx"
// ─────────────────────────────────────────
func SafeRun(fn func()) {
	// TODO: 用 defer + recover 实现
	// _____________
	fn()
}

// ─────────────────────────────────────────
// TODO 3: 预测下面函数的输出顺序，写在注释里
// ─────────────────────────────────────────
func deferQuiz() {
	defer fmt.Println("A")
	defer fmt.Println("B")
	for i := 0; i < 3; i++ {
		defer fmt.Println("loop", i)
	}
	fmt.Println("Hello")

	// TODO 3: 把你预测的输出顺序写在下面注释里：
	//   1. _____________
	//   2. _____________
	//   3. _____________
	//   4. _____________
	//   5. _____________
	//   6. _____________
}

func doExercise() {
	fmt.Println("\n===== 📝 defer/recover 练习 =====")

	fmt.Println("\n--- 练习 1：defer 关闭资源 ---")
	rows, err := queryUsers("SELECT * FROM users")
	fmt.Println("  正常查询:", rows, err)

	rows, err = queryUsers("BAD SQL")
	fmt.Println("  错误查询:", rows, err)

	fmt.Println("\n--- 练习 2：SafeRun ---")
	SafeRun(func() {
		fmt.Println("  ✅ 正常任务")
	})
	SafeRun(func() {
		panic("故意 panic 测试 SafeRun")
	})
	fmt.Println("  ✅ 程序继续，没崩")

	fmt.Println("\n--- 练习 3：预测输出顺序 ---")
	deferQuiz()
}

// ════════════════════════════════════════════════════════════════
// 期望输出（部分）：
// ════════════════════════════════════════════════════════════════
//
// 练习 1：每次查询都看到"连接已关闭"
// 练习 2：故意 panic 被接住，程序不崩
// 练习 3：预测顺序应该是 Hello → loop 2 → loop 1 → loop 0 → B → A
//
// ════════════════════════════════════════════════════════════════
// 🤔 思考题
// ════════════════════════════════════════════════════════════════
//
// Q1: 如果不用 defer，queryUsers 里要确保 conn.Close 被调用，需要写多少次？
// Q2: defer 的执行时机和 JS 的 finally 有什么区别？
