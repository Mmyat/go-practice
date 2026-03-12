package main

import "fmt"

func main() {
    numbers := make([]int, 0, 2)
    fmt.Printf("Initial slice: len=%d cap=%d\n", len(numbers), cap(numbers))

    for i := 1; i <= 5; i++ {
        numbers = append(numbers, i)
        fmt.Printf("time %d: len=%d cap=%d %v\n", i, len(numbers), cap(numbers), numbers)
    }
}