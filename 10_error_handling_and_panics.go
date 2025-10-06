package main

import (
    "errors"
    "fmt"
)

// Example10 演示错误处理、error 接口、自定义错误、panic 与 recover
func Example10() {
    fmt.Println("--- Example10: Error Handling ---")

    if err := mightFail(false); err != nil {
        fmt.Println("error:", err)
    }

    if err := mightFail(true); err != nil {
        fmt.Println("handled panic as error:", err)
    }
}

func mightFail(shouldPanic bool) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered from panic: %v", r)
        }
    }()

    if shouldPanic {
        panic("something bad")
    }

    return errors.New("an example error")
}
