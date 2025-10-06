package main

import "fmt"

// 03_control_flow.go
// 演示条件、循环、switch、defer 和 goto（不推荐常用）。

func main() {
    // if
    x := 5
    if x%2 == 0 {
        fmt.Println("even")
    } else {
        fmt.Println("odd")
    }

    // for 作为传统循环
    sum := 0
    for i := 0; i < 5; i++ {
        sum += i
    }
    fmt.Println("sum:", sum)

    // for as while
    n := 3
    for n > 0 {
        fmt.Println("n:", n)
        n--
    }

    // range
    arr := []string{"a", "b", "c"}
    for i, v := range arr {
        fmt.Println(i, v)
    }

    // switch
    switch x {
    case 1, 3, 5:
        fmt.Println("small odd")
    default:
        fmt.Println("other")
    }

    // defer
    defer fmt.Println("deferred 1")
    defer fmt.Println("deferred 2")
    fmt.Println("before defer")

    // goto
    goto LABEL

LABEL:
    fmt.Println("after goto")
}
