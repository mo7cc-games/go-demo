package main

import (
    "fmt"
    "go-demo/examples/pkg"
)

// 10_packages_modules.go
// 演示包导入、模块路径（以 go.mod 的 module 为基础）以及导出规则（大写开头）。

func main() {
    fmt.Println(pkg.Hello("World"))
    c := &pkg.Counter{}
    c.Inc()
    fmt.Println("counter:", c.N)
}
