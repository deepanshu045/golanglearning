package main

import (
	"fmt"
	
)

func main() {
	// var nums =[]int{1,2}

	var nums = make([]int, 0 , 4)
	nums= append(nums, 4,3,5,6,2)
	

	// var num2 = make([]int , len(nums))

	i:=0
	//delete a element at 
	nums=append(nums[: i], nums[i+1: ]... )

	//insert an element
	ii:=3
	
	nums=append(nums[: ii] , append([]int{88} , nums[ii:]...)...)
	


	fmt.Println(nums)

}