package main

// ════════════════════════════════════════════════════════════════
// 📝 练习题（填空式）
// ════════════════════════════════════════════════════════════════
//
// 完成 3 个 TODO，然后在 main.go 末尾加 doExercise() 调用。

import "fmt"

type Account struct {
	Owner   string
	Balance float64
}

func doExercise() {
	fmt.Println("\n===== 📝 指针练习 =====")

	acc := Account{Owner: "Alice", Balance: 100.0}

	// TODO 1: 调用 deposit 给账户存 50 元
	// 要求：调用后 acc.Balance 必须真的变成 150.0
	// 提示：deposit(?, 50)
	// _____________

	// TODO 2: 调用 withdraw 取出 30 元
	// 要求：取款失败（余额不足）时，返回 error
	// 提示：if err := withdraw(?, ?); err != nil { ... }
	// _____________

	fmt.Printf("最终账户: %+v\n", acc)
}

// ─────────────────────────────────────────
// 提供的函数（只读，理解参数为什么是 *Account）
// ─────────────────────────────────────────

// deposit 存款。要修改 acc 的 Balance，所以必须用指针。
func deposit(acc *Account, amount float64) {
	// TODO 3: 把 amount 加到 acc.Balance 上
	// 提示：acc.Balance += ...   ✨ Go 会自动解引用，不用写 (*acc).Balance
	// _____________
}

// withdraw 取款。如果余额不足，返回错误。
func withdraw(acc *Account, amount float64) error {
	if acc.Balance < amount {
		return fmt.Errorf("余额不足，当前 %.2f 元，需要 %.2f 元", acc.Balance, amount)
	}
	acc.Balance -= amount
	return nil
}

// ════════════════════════════════════════════════════════════════
// 期望输出（实现后）：
// ════════════════════════════════════════════════════════════════
//
// ===== 📝 指针练习 =====
// 最终账户: {Owner:Alice Balance:120}
//
// ════════════════════════════════════════════════════════════════
// 🤔 思考题（无需写代码，自己想清楚）
// ════════════════════════════════════════════════════════════════
//
// Q1: 为什么 deposit 和 withdraw 的参数是 *Account 而不是 Account？
// Q2: 如果改成 Account（不带 *），代码能编译吗？运行结果会怎样？
// Q3: deposit 调用时，第一个参数应该传 acc 还是 &acc？为什么？
