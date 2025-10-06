package main

import "fmt"

// Example03 演示函数、返回值、多返回值、命名返回值以及可变参数
func Example03() {
    fmt.Println("--- Example03: Functions ---")

    // 简单函数调用
    fmt.Println("add:", add(2, 3))

    // 多返回值
    a, b := divmod(10, 3)
    fmt.Println("divmod:", a, b)

    // 命名返回值
    x, y := swap("left", "right")
    fmt.Println("swap:", x, y)

    // 可变参数
    fmt.Println("sum(1,2,3,4):", sum(1, 2, 3, 4))
}

func add(x, y int) int {
    return x + y
}

func divmod(a, b int) (int, int) {
    return a / b, a % b
}

func swap(x, y string) (a, b string) {
    a = y
    b = x
    return
}

func sum(nums ...int) int {
    total := 0
    for _, v := range nums {
        total += v
    }
    return total
}
