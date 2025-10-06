package main

import "fmt"

// 07_generics.go
// Go 1.18+ 的泛型基础示例：泛型函数与泛型类型。

// 泛型函数，约束为可比较的类型
func IndexOf[T comparable](s []T, v T) int {
    for i, x := range s {
        if x == v {
            return i
        }
    }
    return -1
}

// 泛型类型
type Pair[T, U any] struct {
    First  T
    Second U
}

func main() {
    s := []int{3, 5, 7}
    fmt.Println("IndexOf 5:", IndexOf(s, 5))

    p := Pair[int, string]{First: 1, Second: "one"}
    fmt.Println(p)
}
