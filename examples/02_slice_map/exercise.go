package main

// ════════════════════════════════════════════════════════════════
// 📝 练习题（改错式）
// ════════════════════════════════════════════════════════════════
//
// 下面的 buggyDemo 函数有 4 个 bug，请找出并修复。
// 修复后在 main.go 末尾加 buggyDemo() 调用并运行。

import "fmt"

func buggyDemo() {
	fmt.Println("\n===== 📝 改错练习 =====")

	// ─────────────────────────────────────────
	// Bug 1：append 没有重新赋值
	// （Go 编译器很严格，"append 不赋值"会直接编译报错，
	//  所以这个 bug 我们用注释展示，请你脑补它的问题）
	nums := []int{1, 2, 3}
	// ❌ 错误写法：append(nums, 4)        ← 编译报错"value not used"
	// ✅ 正确写法：nums = append(nums, 4)
	nums = append(nums, 4) // 已经修复，请观察输出
	fmt.Println("nums:", nums)
	// 期望输出：nums: [1 2 3 4]

	// ─────────────────────────────────────────
	// Bug 2：用 nil map 直接写入
	var prices map[string]int // ❌ 这里有 bug（没用 make 初始化）
	prices["apple"] = 5
	fmt.Println("prices:", prices)

	// ─────────────────────────────────────────
	// Bug 3：判断 map key 是否存在的方式
	scores := map[string]int{"math": 90}
	if scores["english"] != 0 { // ❌ 用值判断不可靠（万一 english 真的是 0 分呢？）
		fmt.Println("有英语成绩")
	} else {
		fmt.Println("没有英语成绩")
	}

	// ─────────────────────────────────────────
	// Bug 4：切片截取共享底层数组的副作用
	original := []int{1, 2, 3, 4, 5}
	sub := original[1:3]
	sub[0] = 99
	// ❌ 期望 original 不被修改，但实际上被改了
	// 提示：要复制一份独立的切片，需要用 make + copy
	fmt.Println("original:", original)
	fmt.Println("sub:", sub)
}

// ════════════════════════════════════════════════════════════════
// 期望输出（修复后）：
// ════════════════════════════════════════════════════════════════
//
// ===== 📝 改错练习 =====
// nums: [1 2 3 4]
// prices: map[apple:5]
// 没有英语成绩
// original: [1 2 3 4 5]
// sub: [99 3]
//
// ════════════════════════════════════════════════════════════════
// 修复提示
// ════════════════════════════════════════════════════════════════
//
// Bug 1: nums = append(nums, 4)
// Bug 2: prices := make(map[string]int)
// Bug 3: if v, ok := scores["english"]; ok { ... }
// Bug 4: sub := make([]int, 2); copy(sub, original[1:3])
