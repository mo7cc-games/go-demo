package pkg

// examples/pkg/util.go
// 一个简单的包示例，导出函数和类型。

import "fmt"

// Hello 返回问候字符串
func Hello(name string) string {
    return fmt.Sprintf("Hello, %s", name)
}

// exported type
type Counter struct{
    N int
}

func (c *Counter) Inc(){
    c.N++
}

