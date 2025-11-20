package main

import "fmt"

func add(nums ...int) int {
	sum := 0

	for _, v := range nums {
		sum = sum + v
	}

	return sum
}

func main() {
	nums:= []int {33,444, 22,55}

	fmt.Println(add(nums...))
}