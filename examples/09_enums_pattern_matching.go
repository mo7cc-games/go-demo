package main

import "fmt"

// 09_enums_pattern_matching.go
// Go 没有像 Rust 那样的代数数据类型，但可以用 iota 定义枚举常量，用 switch 模拟模式匹配。

type Color int

const (
    Red Color = iota
    Green
    Blue
)

func describeColor(c Color) string {
    switch c {
    case Red:
        return "red"
    case Green:
        return "green"
    case Blue:
        return "blue"
    default:
        return "unknown"
    }
}

// 用接口和类型断言模拟代数数据类型（简化的模式匹配）
type Shape interface{}

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }

func area(s Shape) float64 {
    switch v := s.(type) {
    case Circle:
        return 3.1415 * v.R * v.R
    case Rect:
        return v.W * v.H
    default:
        return 0
    }
}

func main() {
    fmt.Println("Color Red:", describeColor(Red))
    fmt.Println("Circle area:", area(Circle{R: 2}))
    fmt.Println("Rect area:", area(Rect{W: 3, H: 4}))
}
