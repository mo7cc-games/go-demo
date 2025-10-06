package main

import (
    "errors"
    "fmt"
)

// 06_error_handling.go
// 演示错误处理风格：返回 error、自定义错误、panic/recover。

// 返回 error
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("divide by zero")
    }
    return a / b, nil
}

// 自定义错误类型
type MyError struct {
    Msg string
}

func (e *MyError) Error() string {
    return "MyError: " + e.Msg
}

func mayFail(flag bool) error {
    if flag {
        return &MyError{"something went wrong"}
    }
    return nil
}

func main() {
    if v, err := divide(10, 0); err != nil {
        fmt.Println("divide error:", err)
    } else {
        fmt.Println("result:", v)
    }

    if err := mayFail(true); err != nil {
        fmt.Println(err)
    }

    // panic / recover
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("recovered from panic:", r)
        }
    }()

    // 触发 panic
    // panic("fatal")
}
