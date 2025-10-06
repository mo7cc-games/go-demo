package main

import "fmt"

// 将 Person 和 Greeter 定义为包级，以便在其它示例中重用
type Person struct {
    Name string
    Age  int
}

// 方法实现放到类型外
func (p Person) Greet() string {
    return "Hello, I'm " + p.Name
}

func (p *Person) SetAge(age int) {
    p.Age = age
}

// 接口
type Greeter interface {
    Greet() string
}

// Example06 演示结构体、方法、嵌入、构造函数风格和接口（部分）
func Example06() {
    fmt.Println("--- Example06: Structs and Methods ---")

    p := Person{Name: "Alice", Age: 30}
    fmt.Println(p)

    // 方法（值接收者与指针接收者）
    fmt.Println("Greeting:", p.Greet())
    p2 := &p
    p2.SetAge(31)
    fmt.Println("After SetAge:", p)

    // 嵌入
    type Employee struct {
        Person
        Company string
    }
    e := Employee{Person: Person{Name: "Bob", Age: 25}, Company: "Mo7"}
    fmt.Println(e.Name, e.Company)

    // 接口示例
    var greeter Greeter = p
    fmt.Println(greeter.Greet())
}
