package main

import "fmt"

// 02_functions.go
// 演示函数声明、命名返回值、可变参数和匿名函数。

// 简单函数
func add(a, b int) int {
    return a + b
}

// 命名返回值
func divmod(a, b int) (q int, r int) {
    q = a / b
    r = a % b
    return
}

// 可变参数
func sum(nums ...int) int {
    total := 0
    for _, v := range nums {
        total += v
    }
    return total
}

func main() {
    fmt.Println("add:", add(2, 3))
    q, r := divmod(10, 3)
    fmt.Println("divmod:", q, r)
    fmt.Println("sum:", sum(1, 2, 3, 4))

    // 匿名函数
    fn := func(s string) string {
        return "hello " + s
    }
    fmt.Println(fn("world"))
}
