package main

import "fmt"

// Example11 演示泛型（Go 1.18+）与接口（Trait 类比）
func Example11() {
    fmt.Println("--- Example11: Generics and Interfaces ---")

    fmt.Println("Generic sum int:", Sum[int]([]int{1, 2, 3}))
    fmt.Println("Generic sum float:", Sum[float64]([]float64{1.2, 3.4}))

    // 泛型接口示例（通过接口约束）
    var s Summable = IntList{1, 2, 3}
    fmt.Println("Summable interface sum:", s.Sum())
}

// 泛型函数
func Sum[T ~int | ~float64](slice []T) T {
    var total T
    for _, v := range slice {
        total += v
    }
    return total
}

// 接口与实现（Trait 类比）
type Summable interface {
    Sum() int
}

type IntList []int

func (il IntList) Sum() int {
    sum := 0
    for _, v := range il {
        sum += v
    }
    return sum
}
