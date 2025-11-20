package main

import "fmt"

// import "fmt"

// func add(a, b int) int {
// 	return a + b
// }

// func processIt(fn func(a int) int ) int{
// 	fn(4)
// 	return 2
// }

// func processIt() func( a int , b int) int {

// 	return  func( a int , b int) int {
// 		 return a+b
// 	}
// }

func processIt(a , b int) (int , bool){
	return  a+b, false
}
func main() {
	// f:= func(a int)int{
	// 	return 2
	// }

	val, is:=processIt(22, 33)
	fmt.Println(val, is)
	// fmt.Println(add(2,3))
}