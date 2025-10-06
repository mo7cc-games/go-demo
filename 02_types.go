package main

import "fmt"

// Example02 演示基本数据类型、复合类型和类型转换
func Example02() {
    fmt.Println("--- Example02: Types and Conversion ---")

    // 基本类型
    var i int = 42
    var f float64 = 1.2345
    var s string = "Go语言"
    var b bool = false

    fmt.Println(i, f, s, b)

    // 复合类型: 数组, 切片, 字典(map), 通道(channel)
    arr := [3]int{1, 2, 3}
    slice := []int{4, 5, 6}
    m := map[string]int{"x": 1, "y": 2}

    fmt.Println("array:", arr)
    fmt.Println("slice:", slice)
    fmt.Println("map:", m)

    // 类型转换
    var x int = 10
    var y float64 = float64(x) + 0.5
    fmt.Println(x, y)
}
