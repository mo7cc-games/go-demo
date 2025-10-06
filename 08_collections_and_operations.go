package main

import "fmt"

// Example08 演示常见集合（slice,map,array）及常用操作
func Example08() {
    fmt.Println("--- Example08: Collections and Common Operations ---")

    // 切片
    s := []int{1, 2, 3}
    s = append(s, 4)
    fmt.Println("slice:", s)

    // 遍历
    for i, v := range s {
        fmt.Println(i, v)
    }

    // 切片切割
    fmt.Println("slice[1:3]:", s[1:3])

    // map
    m := map[string]int{"a": 1}
    m["b"] = 2
    if v, ok := m["c"]; ok {
        fmt.Println("found c:", v)
    } else {
        fmt.Println("c not found")
    }

    // 删除
    delete(m, "a")
    fmt.Println("map:", m)

    // make 初始化
    ch := make(chan int, 2)
    ch <- 1
    ch <- 2
    close(ch)
    for v := range ch {
        fmt.Println("ch:", v)
    }
}
