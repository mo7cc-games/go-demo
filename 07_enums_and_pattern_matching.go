package main

import "fmt"

// Example07 演示 "枚举"（使用 iota）和简单的模式匹配替代（switch）
func Example07() {
    fmt.Println("--- Example07: Enums and Pattern Matching (via switch) ---")

    type Color int

    const (
        Red Color = iota
        Green
        Blue
    )

    c := Green
    fmt.Println("Color value:", c)

    // 模式匹配风格 switch
    switch c {
    case Red:
        fmt.Println("red")
    case Green:
        fmt.Println("green")
    case Blue:
        fmt.Println("blue")
    default:
        fmt.Println("unknown")
    }

    // 高级：通过类型 switch 模拟模式匹配不同类型
    var x interface{} = 3.14
    switch v := x.(type) {
    case int:
        fmt.Println("int", v)
    case float64:
        fmt.Println("float64", v)
    default:
        fmt.Println("other")
    }
}
