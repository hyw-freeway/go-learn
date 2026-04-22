// 第 2 节：切片（slice）与 map
//
// 运行：go run ./examples/02_slice_map
package main

import "fmt"

func main() {
	fmt.Println("===== 1. 切片基础（≈ JS 数组） =====")
	// JS:  const nums = [1, 2, 3]
	// Go:  nums := []int{1, 2, 3}
	nums := []int{1, 2, 3}
	fmt.Println(nums, "长度:", len(nums))

	fmt.Println("\n===== 2. 创建空切片 =====")
	var empty []int          // nil 切片，len=0 cap=0
	a := []int{}             // 空切片，len=0 cap=0
	b := make([]int, 5)      // 长度=5，cap=5，元素全为 0
	c := make([]int, 0, 10)  // 长度=0，cap=10（预分配容量，性能优化）
	fmt.Printf("empty: %v len=%d cap=%d\n", empty, len(empty), cap(empty))
	fmt.Printf("a:     %v len=%d cap=%d\n", a, len(a), cap(a))
	fmt.Printf("b:     %v len=%d cap=%d\n", b, len(b), cap(b))
	fmt.Printf("c:     %v len=%d cap=%d\n", c, len(c), cap(c))

	fmt.Println("\n===== 3. append 添加元素 =====")
	// JS:  arr.push(4)
	// Go:  arr = append(arr, 4)   ⚠️ 必须重新赋值！
	nums = append(nums, 4, 5, 6)
	fmt.Println(nums)

	// 合并两个切片
	more := []int{7, 8}
	nums = append(nums, more...) // ... 是"展开"，类似 JS 的 ...arr
	fmt.Println(nums)

	fmt.Println("\n===== 4. 切片截取（slicing） =====")
	// JS:  arr.slice(1, 4)
	// Go:  arr[1:4]   ← 左闭右开
	s := []int{10, 20, 30, 40, 50}
	fmt.Println(s[1:4])   // [20 30 40]
	fmt.Println(s[:3])    // [10 20 30]
	fmt.Println(s[2:])    // [30 40 50]
	fmt.Println(s[:])     // 全部

	fmt.Println("\n===== 5. ⚠️ 切片是引用类型！ =====")
	// 截取出来的子切片和原切片【共享底层数组】，改一个会影响另一个
	original := []int{1, 2, 3, 4, 5}
	sub := original[1:4]
	sub[0] = 999
	fmt.Println("original:", original) // [1 999 3 4 5] ← 原数组被改了！
	fmt.Println("sub:", sub)

	fmt.Println("\n===== 6. for range 遍历 =====")
	fruits := []string{"apple", "banana", "cherry"}
	for i, v := range fruits {
		fmt.Printf("  [%d] %s\n", i, v)
	}
	// 不要 index：
	for _, v := range fruits {
		fmt.Println("  仅值:", v)
	}

	fmt.Println("\n===== 7. map 基础（≈ JS 对象） =====")
	// JS:  const m = { name: 'Alice', age: 25 }
	// Go:  m := map[string]int{"a": 1, "b": 2}   ← key 和 value 都要写类型
	person := map[string]string{
		"name": "Alice",
		"city": "Shenzhen",
	}
	fmt.Println(person)
	fmt.Println("name:", person["name"])

	fmt.Println("\n===== 8. 创建空 map =====")
	scores := make(map[string]int)
	scores["math"] = 90
	scores["english"] = 85
	fmt.Println(scores)

	fmt.Println("\n===== 9. ⚠️ map 取不存在的 key 不报错 =====")
	// 返回 value 类型的零值（int 是 0，string 是 ""）
	missing := scores["physics"] // 返回 0，不是 undefined！
	fmt.Println("physics:", missing)

	// 用"逗号 ok"判断是否真的存在
	if v, ok := scores["physics"]; ok {
		fmt.Println("found:", v)
	} else {
		fmt.Println("physics 不存在")
	}

	fmt.Println("\n===== 10. 删除 map key =====")
	delete(scores, "math")
	fmt.Println("删除 math 后:", scores)

	fmt.Println("\n===== 11. 遍历 map（顺序随机！） =====")
	// ⚠️ Go 故意打乱 map 遍历顺序，避免你依赖顺序写 bug
	for k, v := range scores {
		fmt.Printf("  %s=%d\n", k, v)
	}
}

// ════════════════════════════════════════════════════════════════
// 🌟 前端 vs Go 速查
// ════════════════════════════════════════════════════════════════
//
//   操作              JS                          Go
//   ─────────────  ──────────────────────────  ──────────────────────────
//   创建数组       const a = [1, 2]             a := []int{1, 2}
//   长度           a.length                     len(a)
//   添加           a.push(x)                    a = append(a, x)
//   截取           a.slice(1, 3)                a[1:3]
//   合并           [...a, ...b]                 append(a, b...)
//   遍历           a.forEach((v, i) => {})      for i, v := range a {}
//   创建对象       const m = {a: 1}             m := map[string]int{"a": 1}
//   取值           m.a 或 m['a']                m["a"]
//   存在判断       'a' in m                     _, ok := m["a"]
//   删除           delete m.a                   delete(m, "a")
//
// ════════════════════════════════════════════════════════════════
// ⚠️ 常见踩坑
// ════════════════════════════════════════════════════════════════
//
// 1. append 必须重新赋值：a = append(a, x)
// 2. 切片是引用类型，子切片改会影响原切片
// 3. map 取不存在 key 返回零值，不是 undefined
// 4. map 遍历顺序是随机的（Go 故意的）
// 5. nil slice 可以直接 append，但 nil map 不能直接写入（会 panic）
