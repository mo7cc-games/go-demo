package main

import "fmt"

// Example04 演示流程控制: if, switch, for, goto (保守使用)
func Example04() {
    fmt.Println("--- Example04: Control Flow ---")

    // if
    x := 10
    if x%2 == 0 {
        fmt.Println(x, "is even")
    } else {
        fmt.Println(x, "is odd")
    }

    // for: 经典三段式
    for i := 0; i < 3; i++ {
        fmt.Println("for i=", i)
    }

    // for: range
    arr := []string{"a", "b", "c"}
    for idx, val := range arr {
        fmt.Println(idx, val)
    }

    // switch（支持 fallthrough）
    switch x {
    case 1:
        fmt.Println("one")
    case 10:
        fmt.Println("ten")
    default:
        fmt.Println("other")
    }
}
