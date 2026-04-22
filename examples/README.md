# Go 语法速成 · Demo 代码

> 配套教程：`docs/第2.5讲-Go语法速成.md`

每个目录是一节独立的语法速成内容，**可独立运行**。

## 目录结构

```
examples/
├── 01_variables/      变量与类型
├── 02_slice_map/      切片与 map
├── 03_function/       函数与多返回值
├── 04_pointer/        指针（前端最陌生）
├── 05_struct/         结构体与方法
├── 06_error/          错误处理
├── 07_defer_panic/    defer / panic / recover
├── 08_interface/      接口（Go 的灵魂）
├── 09_goroutine/      goroutine / channel / context
└── 10_package/        包与 import
```

## 如何运行

每节都有一个 `main.go`（教学 demo）和 `exercise.go`（练习题）。

### 运行教学 demo

```powershell
# 在项目根目录 e:\AIForLearn\backend 执行
go run ./examples/01_variables
go run ./examples/02_slice_map
# ...以此类推
```

### 做练习题

`exercise.go` 里的练习函数默认是**注释掉的**，需要你按 TODO 提示补全代码后，去 `main.go` 里取消注释对应的调用。

## 推荐学习节奏

| 优先级 | 章节 | 备注 |
|---|---|---|
| ⭐⭐⭐ | 04 指针 / 05 结构体 / 09 goroutine | 前端最陌生，必须吃透 |
| ⭐⭐ | 06 error / 07 defer / 08 接口 | 后端日常 |
| ⭐ | 01-03 / 10 | 快速过一遍即可 |

## 学习提示

1. **先读 main.go**（带详细注释的教学示例）
2. **跑一遍**看输出
3. **改一改**代码看会发生什么
4. **做 exercise.go 的练习**
5. **不会的回头看 docs/第2.5讲-Go语法速成.md**
