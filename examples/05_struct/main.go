// 第 5 节：结构体（struct）与方法
//
// 运行：go run ./examples/05_struct
//
// 🎯 学完本节，你会理解：
//   - Go 没有 class，但有 struct + 方法
//   - 值接收者 vs 指针接收者怎么选
//   - 结构体嵌入（Go 的"继承"替代）
//   - struct tag（用于 JSON 序列化、ORM 映射）
package main

import (
	"encoding/json"
	"fmt"
)

// ════════════════════════════════════════════════════════════════
// 1. 定义结构体
// ════════════════════════════════════════════════════════════════
//
// JS class:               Go struct:
// class User {            type User struct {
//   name: string            Name string
//   age: number             Age  int
// }                       }
//
// ⚠️ 字段名首字母大写 = 包外可见（≈ public）
//    字段名首字母小写 = 包内私有（≈ private）

type User struct {
	Name  string `json:"name"`              // ← 反引号里是 struct tag
	Age   int    `json:"age"`               //   告诉 encoding/json 序列化用什么字段名
	email string `json:"-"`                 //   小写 email = 私有；json:"-" = 不序列化
	Roles []string `json:"roles,omitempty"` //   omitempty: 空值时忽略
}

// ════════════════════════════════════════════════════════════════
// 2. 方法（method）
// ════════════════════════════════════════════════════════════════
//
// 语法：func (接收者) 方法名(参数) 返回值 { ... }
//
// 接收者 = "this"，但写在函数名前面

// 值接收者：u 是 User 的副本
func (u User) Hello() string {
	return "Hi, I'm " + u.Name
}

// 指针接收者：u 是 *User，能修改原对象
func (u *User) GrowUp() {
	u.Age++ // ✨ Go 自动解引用，不用写 (*u).Age++
}

// 工厂函数（Go 没有构造函数，约定 NewXxx）
func NewUser(name string, age int) *User {
	return &User{
		Name: name,
		Age:  age,
	}
}

// ════════════════════════════════════════════════════════════════
// 3. 嵌入（embedding）—— Go 的"继承"替代
// ════════════════════════════════════════════════════════════════

type Address struct {
	City    string
	Country string
}

func (a Address) FullAddress() string {
	return a.City + ", " + a.Country
}

// Employee 嵌入 User 和 Address
// 注意：嵌入没有字段名，直接写类型
type Employee struct {
	User    // 嵌入 User
	Address // 嵌入 Address
	Salary  float64
}

func main() {
	fmt.Println("===== 1. 创建结构体（4 种方式） =====")

	// 方式 1：字面量 + 命名字段（推荐）
	u1 := User{
		Name: "Alice",
		Age:  25,
	}
	fmt.Printf("u1: %+v\n", u1)

	// 方式 2：字面量 + 顺序（不推荐，加字段时容易错位）
	u2 := User{"Bob", 30, "bob@x.com", nil}
	fmt.Printf("u2: %+v\n", u2)

	// 方式 3：var 零值
	var u3 User
	u3.Name = "Charlie"
	fmt.Printf("u3: %+v\n", u3)

	// 方式 4：new() 返回指针
	u4 := new(User)
	u4.Name = "Dave"
	fmt.Printf("u4 (指针): %+v\n", u4)

	fmt.Println("\n===== 2. 调用方法 =====")
	fmt.Println(u1.Hello())

	fmt.Println("\n===== 3. 值接收者 vs 指针接收者 =====")
	u := User{Name: "Eve", Age: 25}
	u.GrowUp() // 即使 u 是值，Go 自动取地址
	fmt.Println("调用 GrowUp 后年龄:", u.Age) // 26

	fmt.Println("\n===== 4. 工厂函数 =====")
	user := NewUser("Frank", 28)
	fmt.Printf("通过工厂创建: %+v\n", user)

	fmt.Println("\n===== 5. 结构体嵌入（继承的替代品） =====")
	emp := Employee{
		User:    User{Name: "Grace", Age: 30},
		Address: Address{City: "Shenzhen", Country: "China"},
		Salary:  50000,
	}

	// 直接调用嵌入类型的方法（像继承）
	fmt.Println(emp.Hello())          // 来自 User
	fmt.Println(emp.FullAddress())    // 来自 Address
	fmt.Println("姓名:", emp.Name)    // 直接访问嵌入字段
	fmt.Println("城市:", emp.City)

	fmt.Println("\n===== 6. JSON 序列化（看 struct tag 效果） =====")
	jsonBytes, _ := json.MarshalIndent(u1, "", "  ")
	fmt.Println(string(jsonBytes))
	// 注意：
	//   - Name → "name"（按 tag）
	//   - email 不出现（小写 + json:"-"）
	//   - roles 不出现（omitempty + nil）

	fmt.Println("\n===== 7. JSON 反序列化 =====")
	jsonStr := `{"name":"Henry","age":40}`
	var u5 User
	if err := json.Unmarshal([]byte(jsonStr), &u5); err != nil {
		fmt.Println("解析错误:", err)
	} else {
		fmt.Printf("反序列化结果: %+v\n", u5)
	}

	fmt.Println("\n===== 8. 值接收者 vs 指针接收者 选哪个？ =====")
	fmt.Println(`
	┌────────────────────────────────────┬──────────────┐
	│ 场景                                │ 选什么       │
	├────────────────────────────────────┼──────────────┤
	│ 方法要修改字段                      │ 指针接收者   │
	│ 结构体很大（>3-4 字段）             │ 指针接收者   │
	│ 类型有 sync.Mutex 等不能复制的字段 │ 必须指针     │
	│ 小的只读方法                        │ 值都行       │
	│ 实现接口时                          │ 看其他方法   │
	└────────────────────────────────────┴──────────────┘
	
	🌟 团队规约：同一个类型的所有方法，要么全用值，要么全用指针，不要混用
	`)
}

// ════════════════════════════════════════════════════════════════
// 🌟 前端 vs Go 速查
// ════════════════════════════════════════════════════════════════
//
//   JS                                Go
//   ────────────────────────────────  ────────────────────────────────
//   class User { name: string }        type User struct { Name string }
//   constructor(name) { this.x = ... } func NewUser(name) *User { ... }
//   sayHi() { return this.name }       func (u User) Hello() string { ... }
//   class Sub extends Base {}          type Sub struct { Base }  // 嵌入
//   JSON.stringify(obj)                json.Marshal(obj)
//   JSON.parse(str)                    json.Unmarshal([]byte(str), &obj)
//
// ════════════════════════════════════════════════════════════════
// 📌 struct tag 常见格式
// ════════════════════════════════════════════════════════════════
//
//   `json:"name"`              JSON 字段名为 name
//   `json:"-"`                 不序列化此字段
//   `json:"name,omitempty"`    空值时省略
//   `gorm:"column:user_name"`  GORM 数据库列名
//   `validate:"required,min=3"` 用于参数校验
//   `binding:"required"`       Gin 参数绑定
