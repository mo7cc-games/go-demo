# Go 学习示例（按序号）

这是一个小型的 Go 示例集，用于学习 Go 的基本语法与常用特性。每个文件命名带有数字前缀，按顺序讲解不同主题。

文件列表与说明：

- `01_variables.go`：变量声明、短变量声明、常量与零值。
- `02_types.go`：基本类型、复合类型（数组、切片、map）、类型转换。
- `03_functions.go`：函数定义、返回值、多返回值、命名返回值、可变参数。
- `04_control_flow.go`：流程控制（if、for、switch、range）。
- `05_ownership_and_memory.go`：Go 的内存模型、值与引用语义、指针、逃逸分析简述。
- `06_structs_and_methods.go`：结构体、方法、嵌入、接口示例。
- `07_enums_and_pattern_matching.go`：iota 枚举用法、类型 switch 模拟模式匹配。
- `08_collections_and_operations.go`：slice、map、channel 的常见操作。
- `09_packages_and_modules.go`：包与模块说明，导入标准库例子。
- `10_error_handling_and_panics.go`：错误处理、panic 与 recover、自定义 error。
- `11_generics_and_interfaces.go`：泛型函数示例与接口（Trait 类比）。
- `12_lifetimes_and_traits.go`：生命周期概念说明（Go 视角）与接口（Trait）。

如何运行：

在项目根目录执行：

```powershell
go run .
```

这会按序调用每个示例函数并打印输出。

练习建议：

- 修改或扩展每个示例，添加更多边界条件和测试。
- 学习并发：创建 goroutine、channel 的更多示例并练习同步。
- 编写单元测试（`*_test.go`），覆盖关键函数。
- 实践模块化：把示例拆分到多个包中，练习 `go mod` 管理依赖。

后续改进（可选）：

- 添加并发专题示例文件（goroutine、sync 包、context）。
- 增加错误与日志实践示例。
- 添加更多泛型用例和性能基准测试（`testing` 包）。

作者：自动生成的示例集合
