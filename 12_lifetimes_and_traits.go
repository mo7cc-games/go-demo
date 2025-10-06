package main

import "fmt"

// Example12 解释生命周期（Go 没有显式生命周期，但有逃逸分析、GC）与 Trait（接口）
func Example12() {
    fmt.Println("--- Example12: Lifetimes & Traits (Go view) ---")

    // 生命周期: Go 没有像 Rust 那样的显式生命周期标注
    // 变量是否在堆上分配由逃逸分析决定，GC 回收无用对象
    f := makeClosure()
    fmt.Println(f())

    // Trait -> 接口
    var g Greeter = &person2{name: "张三"}
    fmt.Println(g.Greet())
}

func makeClosure() func() int {
    x := 10
    return func() int { // 如果闭包被外部持有，x 会逃逸到堆
        x++
        return x
    }
}

type person2 struct{
    name string
}

func (p *person2) Greet() string { return "hello " + p.name }
