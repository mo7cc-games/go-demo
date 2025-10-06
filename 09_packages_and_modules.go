package main

import (
    "fmt"
    "strconv"
)

// Example09 演示包与模块（在单个包内示例）以及如何导入标准库与第三方包
func Example09() {
    fmt.Println("--- Example09: Packages and Modules ---")

    // 标准库
    n := 123
    s := strconv.Itoa(n)
    fmt.Println("strconv.Itoa:", s)

    // 模块说明（注释）
    fmt.Println("模块化通过 go.mod 管理，包名决定导入路径。")
}
