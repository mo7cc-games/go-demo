package main

import "fmt"

// 08_ownership_pointers.go
// Go 与 Rust 不同，没有所有权语义，但有指针、值/引用类型的区别和值语义。
// 本示例说明指针、拷贝行为和内存共享。

type Data struct {
    N int
}

func mutateByValue(d Data) {
    d.N = 100
}

func mutateByPointer(d *Data) {
    d.N = 200
}
}

func main() {
    d := Data{N: 1}
    mutateByValue(d)
    fmt.Println("after value:", d.N) // 仍为 1
    mutateByPointer(&d)
    fmt.Println("after pointer:", d.N) // 变为 200

    // nil 指针
    var p *Data
    fmt.Println("nil pointer:", p)
}
