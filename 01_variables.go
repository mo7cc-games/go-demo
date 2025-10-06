package main

import "fmt"

// Example01 演示变量声明、短变量声明以及常量
func Example01() {
    fmt.Println("--- Example01: Variables and Constants ---")

    // 1. 显式声明
    var a int = 10
    var b float64 = 3.14

    // 2. 类型推断
    var c = "hello"

    // 3. 短变量声明（只能在函数内）
    d := true

    // 4. 常量
    const Pi = 3.14159

    fmt.Println("a:", a)
    fmt.Println("b:", b)
    fmt.Println("c:", c)
    fmt.Println("d:", d)
    fmt.Println("Pi:", Pi)

    // 5. 零值
    var e int
    var f string
    fmt.Println("zero values -> e:", e, "f:'"+f+"'")
}
