# Go 语法速查卡（前端视角）

> 📋 一页纸速查表。配合 `第2.5讲-Go语法速成.md` 使用。  
> 💡 **建议打印 / 截图，贴显示器边上**。

---

## 1. 变量与类型

| JS / TS | Go |
|---|---|
| `let x = 10` | `x := 10` |
| `let x: number = 10` | `var x int = 10` |
| `const PI = 3.14` | `const PI = 3.14` |
| `let x` | `var x int` （= 0，不是 undefined） |
| `String(123)` | `fmt.Sprintf("%d", 123)` |
| `Number("123")` | `strconv.Atoi("123")` |
| `parseFloat("1.5")` | `strconv.ParseFloat("1.5", 64)` |
| `typeof x` | `fmt.Sprintf("%T", x)` |

**零值表**：`int=0` / `float=0.0` / `string=""` / `bool=false` / 其他=`nil`

---

## 2. 切片（slice）≈ JS 数组

| 操作 | JS | Go |
|---|---|---|
| 创建 | `const a = [1, 2]` | `a := []int{1, 2}` |
| 创建空数组 | `[]` | `[]int{}` 或 `make([]int, 0, 10)` |
| 长度 | `a.length` | `len(a)` |
| 追加 | `a.push(x)` | `a = append(a, x)` |
| 合并 | `[...a, ...b]` | `append(a, b...)` |
| 截取 | `a.slice(1, 3)` | `a[1:3]` |
| 复制 | `[...a]` | `b := make([]int, len(a)); copy(b, a)` |
| 遍历 | `a.forEach((v,i)=>{})` | `for i, v := range a {}` |
| 排序 | `a.sort((x,y)=>x-y)` | `sort.Ints(a)` |
| 包含 | `a.includes(x)` | 自己写 / `slices.Contains(a, x)` |

⚠️ **append 必须重新赋值** / **切片是引用类型**

---

## 3. map ≈ JS 对象

| 操作 | JS | Go |
|---|---|---|
| 创建 | `{a: 1}` | `map[string]int{"a": 1}` |
| 空 map | `{}` | `make(map[string]int)` |
| 取值 | `m.a` 或 `m['a']` | `m["a"]` |
| 写入 | `m.a = 1` | `m["a"] = 1` |
| 删除 | `delete m.a` | `delete(m, "a")` |
| 存在判断 | `'a' in m` | `_, ok := m["a"]` |
| 遍历 | `for (let k in m)` | `for k, v := range m` |
| 长度 | `Object.keys(m).length` | `len(m)` |

⚠️ **遍历顺序随机** / **取不存在的 key 返回零值**（不报错）

---

## 4. 函数

| JS | Go |
|---|---|
| `function f(a, b) {}` | `func f(a, b int) {}` |
| `(a, b) => a + b` | `func(a, b int) int { return a+b }` |
| `function f(...args) {}` | `func f(args ...int) {}` |
| `f(...arr)` | `f(arr...)` |
| `return [a, b]` | `return a, b` |
| `try/catch` | `if err != nil { ... }` |

**铁律**：返回值最后一个永远是 `error`

---

## 5. 指针 ⭐

| 语法 | 含义 |
|---|---|
| `&x` | 取 x 的地址 |
| `*p` | 解引用 p |
| `*T` | 指向 T 的指针类型 |
| `nil` | 指针的零值 |

**何时用指针**：
- ✅ 函数要修改原对象
- ✅ 结构体大（>3-4 字段）
- ✅ 表达"可能没有"
- ✅ 类型含 `sync.Mutex`

⚠️ **解引用 nil 会 panic**

---

## 6. 结构体 ⭐

```go
type User struct {
    Name string `json:"name"`     // 大写=公开
    Age  int    `json:"age"`
    email string                  // 小写=私有
}

func (u User) Hello() string { ... }     // 值接收者
func (u *User) GrowUp()       { u.Age++ } // 指针接收者

func NewUser(name string) *User { ... }   // 工厂函数
```

**嵌入（替代继承）**：
```go
type Employee struct {
    User           // 嵌入，没有字段名
    Salary float64
}
emp.Hello()    // 直接调用嵌入类型的方法
```

**常用 struct tag**：
- `json:"name"` / `json:"-"` / `json:"name,omitempty"`
- `gorm:"column:user_name"`
- `binding:"required"`

---

## 7. 错误处理

```go
result, err := someFunc()
if err != nil {
    return nil, fmt.Errorf("调用失败: %w", err)  // %w 包装
}

errors.Is(err, ErrNotFound)            // 判断特定错误
errors.As(err, &myErr)                 // 转成具体类型

errors.New("简单错误")                  // 创建错误
fmt.Errorf("格式化: %d", n)             // 带参数
```

| JS | Go |
|---|---|
| `throw new Error('xxx')` | `return errors.New("xxx")` |
| `try { } catch (e) { }` | `if err != nil { }` |
| `e instanceof Foo` | `errors.As(err, &myErr)` |

---

## 8. defer / panic / recover

```go
// defer：函数返回前执行（LIFO 顺序）
defer f.Close()
defer mu.Unlock()

// 捕获 panic
defer func() {
    if r := recover(); r != nil {
        log.Println("panic:", r)
    }
}()

// SafeGo（生产推荐）
func SafeGo(name string, fn func()) {
    go func() {
        defer func() {
            if r := recover(); r != nil {
                log.Printf("[SafeGo] %s panic: %v", name, r)
            }
        }()
        fn()
    }()
}
```

**何时用 panic？** 只在"启动失败"和"不可恢复 bug"。业务错误用 `error`。

---

## 9. 接口（隐式实现）

```go
type Animal interface {
    Sound() string
}

// 不需要 implements，方法签名匹配即自动实现
type Dog struct{}
func (d Dog) Sound() string { return "汪" }

var a Animal = Dog{}      // 直接赋值
```

**类型断言**：
```go
v, ok := x.(string)               // 安全形式
switch v := x.(type) {            // 类型 switch
case int:    ...
case string: ...
}
```

**any = interface{}**（Go 1.18+）

---

## 10. goroutine / channel / context ⭐

```go
// goroutine
go func() { ... }()

// WaitGroup
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    // ...
}()
wg.Wait()

// Mutex
var mu sync.Mutex
mu.Lock()
defer mu.Unlock()

// channel
ch := make(chan int, 10)
ch <- 42                  // 发送
v := <-ch                 // 接收
close(ch)                 // 关闭
for v := range ch { ... } // 遍历直到关闭

// channel 方向
func producer(out chan<- int) {}   // 只发
func consumer(in  <-chan int) {}   // 只收

// select
select {
case msg := <-ch1:    fmt.Println(msg)
case ch2 <- 42:       fmt.Println("sent")
case <-time.After(time.Second): fmt.Println("timeout")
}

// context（生产必备）
ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
defer cancel()
db.QueryContext(ctx, "SELECT ...")
```

---

## 11. 包与 import

```go
package main           // 可执行入口
package handler        // 库包

import (
    "fmt"                                      // 标准库
    "github.com/gin-gonic/gin"                 // 第三方
    "github.com/ai-learn/backend/internal/x"   // 项目内部
)

import _ "github.com/lib/pq"   // 只执行 init，不用符号
import g "github.com/foo/bar"  // 起别名
```

| 写法 | 可见性 |
|---|---|
| `func Foo()` | 大写 = 包外可见 |
| `func foo()` | 小写 = 包内私有 |

| 目录 | 作用 |
|---|---|
| `cmd/` | 可执行入口 |
| `internal/` | 编译器强制私有 |
| `pkg/` | 公开复用 |

---

## 12. 常用标准库速查

| 包 | 用途 | 常用 |
|---|---|---|
| `fmt` | 格式化输出 | `Println` `Printf` `Sprintf` `Errorf` |
| `strings` | 字符串 | `HasPrefix` `Split` `Replace` `Contains` |
| `strconv` | 类型转换 | `Atoi` `Itoa` `ParseFloat` |
| `time` | 时间 | `Sleep` `Now` `Duration` `After` |
| `os` | 系统 | `Open` `Getenv` `Args` `Exit` |
| `io` | IO 抽象 | `Reader` `Writer` `Copy` |
| `net/http` | HTTP | `Get` `Post` `ListenAndServe` |
| `encoding/json` | JSON | `Marshal` `Unmarshal` |
| `errors` | 错误 | `New` `Is` `As` |
| `sync` | 并发 | `Mutex` `WaitGroup` `Once` |
| `context` | 上下文 | `Background` `WithTimeout` `WithCancel` |

---

## 13. 常用格式化动词（fmt）

| 动词 | 说明 | 示例 |
|---|---|---|
| `%v` | 默认格式 | `42` `[1 2 3]` |
| `%+v` | 结构体含字段名 | `{Name:Alice Age:25}` |
| `%#v` | Go 语法格式 | `main.User{Name:"Alice", Age:25}` |
| `%T` | 类型 | `int` `*main.User` |
| `%d` | 整数 | `42` |
| `%f` `%.2f` | 浮点 | `3.140000` `3.14` |
| `%s` | 字符串 | `hello` |
| `%q` | 带引号的字符串 | `"hello"` |
| `%t` | 布尔 | `true` |
| `%p` | 指针地址 | `0xc000010030` |
| `%w` | 错误包装（仅 Errorf） | - |

---

## 14. 高频陷阱清单

| # | 陷阱 | 防御 |
|---|---|---|
| 1 | `append` 不赋值 | `a = append(a, x)` |
| 2 | nil map 写入 | `m := make(map[K]V)` |
| 3 | 切片共享底层数组 | `make + copy` 复制 |
| 4 | 解引用 nil 指针 | `if p != nil` |
| 5 | 忽略 error | 显式检查 `if err != nil` |
| 6 | for + goroutine 闭包变量 | `go func(i int) {}(i)` |
| 7 | 子 goroutine panic | 用 SafeGo |
| 8 | context 不 cancel | `defer cancel()` |
| 9 | channel 未关闭导致泄漏 | 发送方关闭 |
| 10 | 字符串比较 error | 用 `errors.Is/As` |

---

## 15. 项目自检清单（写代码前过一遍）

```
□ 函数返回 error 了吗？调用时检查了吗？
□ 资源（文件/连接/锁）打开后立刻 defer 关闭了吗？
□ 共享变量加锁了吗？或者用 channel 替代？
□ 每个 go func() 都用 SafeGo 了吗？
□ context 传到下游了吗？defer cancel 了吗？
□ struct 是值接收者还是指针接收者？团队规约统一了吗？
□ 包外可见的字段/函数有必要吗？能私有就私有
□ 接口够小吗？（标准库平均 1-2 个方法）
```

---

> 💪 这张速查卡覆盖了你 90% 的日常 Go 编码场景。  
> 卡壳时回来翻一翻，比硬背语法书高效 10 倍。
