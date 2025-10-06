````markdown
# go-demo

这是一个面向学习 Go 的示例仓库，每个 `examples/` 下的文件按数字前缀排列，覆盖 Go 主要语法点与特性。

示例列表：

- `examples/01_variables_types.go`：变量与基本数据类型
- `examples/02_functions.go`：函数、命名返回值、可变参数、匿名函数
- `examples/03_control_flow.go`：条件、循环、switch、defer、goto
- `examples/04_structs_interfaces.go`：结构体、方法、接口、嵌入
- `examples/05_collections.go`：数组、切片、map
- `examples/06_error_handling.go`：错误处理、panic/recover、自定义错误
- `examples/07_generics.go`：泛型函数与泛型类型
- `examples/08_ownership_pointers.go`：指针与值语义（Go 没有所有权系统）
- `examples/09_enums_pattern_matching.go`：iota 枚举、类型断言模拟模式匹配
- `examples/10_packages_modules.go`：包与模块、导出规则（大写开头）
- `examples/11_lifetimes_gc.go`：闭包捕获与 GC 简要说明
- `examples/12_misc_tips.go`：格式化、vet、test 与并发提示

如何运行某个示例（在仓库根目录）：

```powershell
go run ./examples/01_variables_types.go
go run ./examples/10_packages_modules.go
```
````

建议：安装 Go 1.18+（建议 1.25+），使用 `go env` 检查 GOPATH/GOFLAGS。更多学习资源请参考官方文档 https://go.dev

```
# go-demo
```
