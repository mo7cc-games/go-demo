package main

import "fmt"

// 04_structs_interfaces.go
// 演示结构体、方法、接口与嵌入（类似 Trait 的使用）。

// 结构体
type Person struct {
    Name string
    Age  int
}

// 结构体方法（值接收者）
func (p Person) Greet() string {
    return fmt.Sprintf("Hi, I'm %s, %d", p.Name, p.Age)
}

// 指针接收者
func (p *Person) HaveBirthday() {
    p.Age++
}

// 接口（类似 Trait）
type Greeter interface {
    Greet() string
}

func SayHello(g Greeter) {
    fmt.Println(g.Greet())
}

func main() {
    p := Person{"Alice", 30}
    SayHello(p)
    p.HaveBirthday()
    fmt.Println(p.Greet())

    // 嵌入
    type Employee struct {
        Person
        Role string
    }
    e := Employee{Person{"Bob", 25}, "Developer"}
    fmt.Println(e.Greet())
}
