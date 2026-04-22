package main

// ════════════════════════════════════════════════════════════════
// 📝 练习题（改错式）
// ════════════════════════════════════════════════════════════════
//
// 下面的代码有 5 个错误处理"反模式"，请找出并修复。

import (
	"fmt"
	"strconv"
)

// 模拟数据
var userDatabase = map[int]string{
	1: "Alice",
	2: "Bob",
}

// ─────────────────────────────────────────
// Bug 1：忽略 error
// ─────────────────────────────────────────
func badGetAge() {
	age, _ := strconv.Atoi("abc") // ❌ 忽略错误，age=0，可能造成业务 bug
	fmt.Println("年龄:", age)
}

// ─────────────────────────────────────────
// Bug 2：错误链没保留（用 errors.New 而不是 fmt.Errorf）
// ─────────────────────────────────────────
func badQueryUser(id int) error {
	if _, err := getUserFromDB(id); err != nil {
		// ❌ 丢失了原始错误信息
		return fmt.Errorf("查询用户失败")
	}
	return nil
}

// ─────────────────────────────────────────
// Bug 3：业务错误用 panic
// ─────────────────────────────────────────
func badValidate(age int) {
	if age < 0 {
		panic("年龄不能为负数") // ❌ 业务错误应该返回 error
	}
}

// ─────────────────────────────────────────
// Bug 4：错误判断用字符串比较
// ─────────────────────────────────────────
func badCheckUser(id int) {
	err := someFunc(id)
	if err != nil && err.Error() == "用户不存在" { // ❌ 字符串比较脆弱
		fmt.Println("用户不存在")
	}
}

// ─────────────────────────────────────────
// Bug 5：error != nil 但还使用了第一个返回值
// ─────────────────────────────────────────
func badUse() {
	user, err := getUserFromDB(999)
	fmt.Println("用户名:", user) // ❌ err 不为 nil 时 user 是空字符串/零值，不应该用
	if err != nil {
		fmt.Println("错误:", err)
	}
}

// ─────────────────────────────────────────
// 辅助函数
// ─────────────────────────────────────────
func getUserFromDB(id int) (string, error) {
	if name, ok := userDatabase[id]; ok {
		return name, nil
	}
	return "", ErrUserNotFound // 复用 main.go 里定义的哨兵错误
}

func someFunc(id int) error {
	_, err := getUserFromDB(id)
	return err
}

func doExercise() {
	fmt.Println("\n===== 📝 错误处理改错练习 =====")
	// 修复 5 个 bug 后，把这些函数都调用一遍验证
	// badGetAge()
	// badQueryUser(999)
	// badValidate(-1)
	// badCheckUser(999)
	// badUse()
}

// ════════════════════════════════════════════════════════════════
// 修复提示
// ════════════════════════════════════════════════════════════════
//
// Bug 1: 检查 err 并返回错误，或用 default 值
// Bug 2: return fmt.Errorf("查询用户失败: %w", err)
// Bug 3: 改成 return error
// Bug 4: 用 errors.Is(err, ErrUserNotFound)
// Bug 5: 把 fmt.Println 移到 if err == nil 块内
