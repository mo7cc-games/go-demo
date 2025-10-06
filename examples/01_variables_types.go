package main

import "fmt"

// 01_variables_types.go
// 演示变量、基本数据类型、零值和短变量声明。

func main() {
    // 显式声明
    var a int = 10
    var b string = "hello"

    // 类型推断
    var c = 3.14

    // 短变量声明（只能在函数内部使用）
    d := true

    // 多重赋值
    x, y := 1, "two"

    fmt.Println("a:", a)
    fmt.Println("b:", b)
    fmt.Println("c:", c)
    fmt.Println("d:", d)
    fmt.Println("x, y:", x, y)

    // 零值
    var i int
    var s string
    var f float64
    var p *int
    fmt.Println("zero values:", i, s, f, p)
}
