package main

import "fmt"

// Example05 讲解 Go 的所有权理念与内存管理（与 Rust 的所有权不同），主要通过垃圾回收、值与引用语义、逃逸分析说明
func Example05() {
    fmt.Println("--- Example05: Ownership & Memory (Go style) ---")

    // 值语义 vs 引用语义
    a := 100
    b := a // 复制
    b = 200
    fmt.Println("a:", a, "b:", b)

    // 引用类型（切片、map、channel）传递的是引用
    s1 := []int{1, 2, 3}
    s2 := s1
    s2[0] = 99
    fmt.Println("s1:", s1, "s2:", s2)

    // 指针示例
    p := &a
    fmt.Println("pointer p points to:", *p)

    // 堆/栈与逃逸分析说明（注释）
    fmt.Println("Go 使用垃圾回收，逃逸分析决定变量在堆或栈上分配。")
}
