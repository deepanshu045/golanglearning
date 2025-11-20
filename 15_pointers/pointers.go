package main

import "fmt"

func show(nums *int){
	*nums=5
	fmt.Println("value in showfnc ", *nums)
}

func main() {
	nums := 2
	na:= &nums
    *na= 5


	// show(&nums)

	fmt.Println("var inside main ", nums , *na)
}