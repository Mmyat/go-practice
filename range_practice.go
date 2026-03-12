package main

import "fmt"

func main() {
	// iterate a slice
	nums := []int{10, 20, 30, 40}
	fmt.Printf("Initial slice: %v\n", nums)
	for i, v := range nums {
		fmt.Printf("nums[%d] = %d\n", i, v)
	}

	// iterate a map
	ages := map[string]int{
		"alice": 30,
		"bob":   25,
		"carol": 27,
	}
	fmt.Printf("Initial map: %v\n", ages)
	for k, v := range ages {
		fmt.Printf("key=%s value=%d\n", k, v)
	}
}