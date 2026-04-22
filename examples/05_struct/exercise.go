package main

// ════════════════════════════════════════════════════════════════
// 📝 练习题（实战式）
// ════════════════════════════════════════════════════════════════
//
// 设计一个简化版的"购物车"，理解结构体 + 方法 + 嵌入。
// 完成 4 个 TODO 后在 main.go 末尾加 doExercise() 调用。

import "fmt"

// ─────────────────────────────────────────
// TODO 1: 定义 Product 结构体
// 字段：
//   - ID    int     JSON 字段名 "id"
//   - Name  string  JSON 字段名 "name"
//   - Price float64 JSON 字段名 "price"
// ─────────────────────────────────────────
// type Product struct {
//     // ...
// }

// ─────────────────────────────────────────
// TODO 2: 定义 CartItem，嵌入 Product，再加一个数量字段
// 字段：
//   - 嵌入 Product
//   - Quantity int
// ─────────────────────────────────────────
// type CartItem struct {
//     // ...
// }

// ─────────────────────────────────────────
// TODO 3: 给 CartItem 加一个 Subtotal 方法，返回小计
// 公式：单价 × 数量
// 提示：func (c CartItem) Subtotal() float64 { ... }
// ─────────────────────────────────────────

// ─────────────────────────────────────────
// TODO 4: 定义 Cart 结构体 + AddItem 方法 + Total 方法
//   - Cart 字段：Items []CartItem
//   - AddItem(item CartItem)：往 Items 里加一个商品（必须用指针接收者，因为要改 slice）
//   - Total() float64：返回所有 Subtotal 的总和
// ─────────────────────────────────────────
// type Cart struct {
//     // ...
// }
//
// func (c *Cart) AddItem(item CartItem) {
//     // ...
// }
//
// func (c Cart) Total() float64 {
//     // ...
// }

func doExercise() {
	fmt.Println("\n===== 📝 结构体练习 =====")

	// 取消下面的注释，验证你的实现：
	/*
		cart := &Cart{}
		cart.AddItem(CartItem{
			Product:  Product{ID: 1, Name: "iPhone", Price: 5999.0},
			Quantity: 2,
		})
		cart.AddItem(CartItem{
			Product:  Product{ID: 2, Name: "AirPods", Price: 1299.0},
			Quantity: 1,
		})

		for _, item := range cart.Items {
			// 注意：item.Name 是直接访问 Product 嵌入的字段
			fmt.Printf("  %s × %d = %.2f\n", item.Name, item.Quantity, item.Subtotal())
		}
		fmt.Printf("总计: %.2f\n", cart.Total())
	*/
}

// ════════════════════════════════════════════════════════════════
// 期望输出（实现后）：
// ════════════════════════════════════════════════════════════════
//
// ===== 📝 结构体练习 =====
//   iPhone × 2 = 11998.00
//   AirPods × 1 = 1299.00
// 总计: 13297.00
//
// ════════════════════════════════════════════════════════════════
// 🤔 思考题
// ════════════════════════════════════════════════════════════════
//
// Q1: AddItem 为什么必须用指针接收者 *Cart？
//     提示：append 后 Items 会变化，值接收者拿到的是副本
//
// Q2: Subtotal 用值接收者 (c CartItem) 行不行？为什么？
//
// Q3: 如果 Cart 字段改成 Items []*CartItem（存指针），有什么好处和坏处？
