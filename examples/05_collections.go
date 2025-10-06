package main

import "fmt"

// 05_collections.go
// 演示常见集合：数组、切片、映射（map）及常见操作。

func main() {
    // 数组
    var arr [3]int = [3]int{1, 2, 3}
    fmt.Println("array:", arr)

    // 切片
    s := []int{4, 5, 6}
    s = append(s, 7)
    fmt.Println("slice:", s)

    // 切片截取
    t := s[1:3]
    fmt.Println("slice range:", t)

    // map
    m := map[string]int{"a": 1, "b": 2}
    m["c"] = 3
    fmt.Println("map:", m)

    // 遍历 map（无序）
    for k, v := range m {
        fmt.Println(k, v)
    }

    // 删除元素
    delete(m, "b")
    fmt.Println("after delete:", m)
}
