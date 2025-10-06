package main

import "fmt"

// 11_lifetimes_gc.go
// Go 没有显式生命周期注解，GC 管理内存。演示闭包对变量的捕获与垃圾回收的基本概念。

func counter() func() int {
    n := 0
    return func() int {
        n++
        return n
    }
}

func main() {
    c := counter()
    fmt.Println(c())
    fmt.Println(c())

    // 大致说明：局部变量若被闭包引用不会被立即回收，直到闭包不再使用。
}
