package main

// ════════════════════════════════════════════════════════════════
// 📝 练习题（实战式）
// ════════════════════════════════════════════════════════════════
//
// 实现 3 个函数，然后在 main.go 末尾加 doExercise() 调用并运行。

import (
	"errors"
	"fmt"
)

func doExercise() {
	fmt.Println("\n===== 📝 函数练习 =====")

	// 测试 1：parseAge
	if age, err := parseAge("25"); err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("年龄:", age)
	}

	if _, err := parseAge("abc"); err != nil {
		fmt.Println("预期错误:", err)
	}

	// 测试 2：minMax
	min, max := minMax([]int{3, 1, 4, 1, 5, 9, 2, 6})
	fmt.Printf("min=%d max=%d\n", min, max)

	// 测试 3：filter
	evens := filter([]int{1, 2, 3, 4, 5, 6}, func(n int) bool {
		return n%2 == 0
	})
	fmt.Println("偶数:", evens)
}

// ─────────────────────────────────────────
// TODO 1: 实现 parseAge
// 需求：把字符串转成整数年龄
//   - 转换成功，返回 (age, nil)
//   - 转换失败，返回 (0, error)
//   - age 必须是 1-150 之间，否则返回 "年龄超出范围"
//
// 提示：用 strconv.Atoi(s string) (int, error) 做字符串转数字
// 别忘了在文件顶部 import "strconv"
func parseAge(s string) (int, error) {
	// TODO: 实现
	return 0, errors.New("未实现")
}

// ─────────────────────────────────────────
// TODO 2: 实现 minMax
// 需求：找出切片里的最小值和最大值，同时返回两者
//   - 如果切片为空，返回 (0, 0)
//
// 提示：多返回值
func minMax(nums []int) (int, int) {
	// TODO: 实现
	return 0, 0
}

// ─────────────────────────────────────────
// TODO 3: 实现 filter（高阶函数）
// 需求：过滤切片，保留 predicate 返回 true 的元素
//
// 提示：predicate 是 func(int) bool 类型的函数
func filter(nums []int, predicate func(int) bool) []int {
	// TODO: 实现
	return nil
}

// ════════════════════════════════════════════════════════════════
// 期望输出（实现后）：
// ════════════════════════════════════════════════════════════════
//
// ===== 📝 函数练习 =====
// 年龄: 25
// 预期错误: ...（你定义的错误）
// min=1 max=9
// 偶数: [2 4 6]
