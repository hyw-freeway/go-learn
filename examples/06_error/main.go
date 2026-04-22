// 第 6 节：错误处理（error）
//
// 运行：go run ./examples/06_error
//
// 🎯 学完本节，你会理解：
//   - 为什么 Go 函数总是返回 (xxx, error)
//   - 为什么 if err != nil 满天飞反而是好事
//   - %w 包装错误是什么意思
//   - 如何判断错误的"种类"
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func main() {
	fmt.Println("===== 1. 错误处理三段式（最常见模式） =====")
	// 标志性写法：调用 → 检查错误 → 用结果
	if num, err := strconv.Atoi("123"); err != nil {
		fmt.Println("解析失败:", err)
	} else {
		fmt.Println("解析成功:", num)
	}

	if _, err := strconv.Atoi("abc"); err != nil {
		fmt.Println("解析失败:", err) // 这里会触发
	}

	fmt.Println("\n===== 2. 创建错误的两种方式 =====")
	err1 := errors.New("简单的错误信息")
	err2 := fmt.Errorf("带格式的错误：用户 %s 不存在", "Alice")
	fmt.Println(err1)
	fmt.Println(err2)

	fmt.Println("\n===== 3. ⭐ 错误包装（%w）—— Go 1.13+ 标准做法 =====")
	// 把底层错误"包装"成新错误，保留原始链路
	if err := readConfig(); err != nil {
		fmt.Println("最外层看到的错误:", err)
		// 输出：加载配置失败: 解析配置失败: open notexist.yaml: ...
	}

	fmt.Println("\n===== 4. errors.Is —— 判断错误是不是某个特定错误 =====")
	// 类比 JS：if (err.code === 'ENOENT')
	_, err := os.Open("/no/such/file")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("✅ 文件不存在错误，可以特殊处理")
	}

	fmt.Println("\n===== 5. errors.As —— 把错误转成具体类型 =====")
	// 类比 JS：if (err instanceof MyCustomError)
	if err := process("invalid"); err != nil {
		var myErr *ValidationError
		if errors.As(err, &myErr) {
			fmt.Printf("✅ 是校验错误：字段=%s 原因=%s\n", myErr.Field, myErr.Reason)
		}
	}

	fmt.Println("\n===== 6. 自定义错误类型 =====")
	if err := registerUser("a"); err != nil {
		fmt.Println(err)
	}

	fmt.Println("\n===== 7. 哨兵错误（sentinel errors） =====")
	// 包级别的错误变量，方便外部 errors.Is 判断
	if err := findUser(0); errors.Is(err, ErrUserNotFound) {
		fmt.Println("✅ 命中 ErrUserNotFound")
	}
}

// ════════════════════════════════════════════════════════════════
// 错误包装链：底层 → 中层 → 上层，每层都加上下文
// ════════════════════════════════════════════════════════════════

func readConfig() error {
	if err := parseConfig(); err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}
	return nil
}

func parseConfig() error {
	if err := openFile("notexist.yaml"); err != nil {
		return fmt.Errorf("解析配置失败: %w", err)
	}
	return nil
}

func openFile(path string) error {
	_, err := os.Open(path)
	return err // 直接返回底层错误
}

// ════════════════════════════════════════════════════════════════
// 自定义错误类型
// ════════════════════════════════════════════════════════════════

// ValidationError 是个结构体，实现了 error 接口
// （error 接口只要求一个方法：Error() string）
type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("字段 [%s] 校验失败：%s", e.Field, e.Reason)
}

func process(input string) error {
	if input == "invalid" {
		return &ValidationError{
			Field:  "input",
			Reason: "格式不正确",
		}
	}
	return nil
}

func registerUser(name string) error {
	if len(name) < 3 {
		return &ValidationError{
			Field:  "name",
			Reason: "长度必须至少 3 个字符",
		}
	}
	return nil
}

// ════════════════════════════════════════════════════════════════
// 哨兵错误：包级别的错误变量
// ════════════════════════════════════════════════════════════════

var (
	ErrUserNotFound = errors.New("用户不存在")
	ErrUserBanned   = errors.New("用户已封禁")
)

func findUser(id int) error {
	if id == 0 {
		return ErrUserNotFound
	}
	return nil
}

// ════════════════════════════════════════════════════════════════
// 🌟 前端 vs Go 速查
// ════════════════════════════════════════════════════════════════
//
//   场景            JS                              Go
//   ─────────────  ──────────────────────────────  ──────────────────────────────
//   抛错            throw new Error('xxx')          return errors.New("xxx")
//   抛带格式错误    throw new Error(`x ${y}`)       return fmt.Errorf("x %d", y)
//   捕获错误        try { ... } catch (e) { ... }   if err != nil { ... }
//   错误链           cause: err（Error options）     fmt.Errorf("...: %w", err)
//   判断错误类型    e instanceof MyError            errors.As(err, &myErr)
//   判断特定错误    e.code === 'ENOENT'             errors.Is(err, os.ErrNotExist)
//
// ════════════════════════════════════════════════════════════════
// 🔑 核心要点
// ════════════════════════════════════════════════════════════════
//
// 1. error 是个接口，只要求实现 Error() string 方法
// 2. 不存在错误时返回 nil
// 3. 接收返回值时永远要检查 error
// 4. 包装错误用 %w，保留错误链
// 5. 哨兵错误用 errors.Is 判断，自定义类型用 errors.As
//
// ════════════════════════════════════════════════════════════════
// ⚠️ 反模式（千万别这样写）
// ════════════════════════════════════════════════════════════════
//
// ❌ result, _ := someFunc()    // 忽略错误（除非真的不在乎）
// ❌ if err != nil { panic(err) }  // 业务错误用 panic（应该返回 error）
// ❌ if err.Error() == "not found"  // 字符串比较错误（用 errors.Is）
// ❌ return errors.New(fmt.Sprintf(...))  // 用 fmt.Errorf 即可
