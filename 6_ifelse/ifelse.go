package main

import "fmt"

func main() {

	// age := 16

	// if age > 18 {
	// 	fmt.Print("You are an adult !")
	// }else if age >12 {
	// 	fmt.Println("you are a teenager")
	// }else {
	// 	fmt.Println("You are a child")
	// }

	if age := 22 ; age > 22{
		fmt.Println("you are an adult")
	}else if age > 18 {
		fmt.Println("You are also an adult")
	}else {
		fmt.Println("you are a child")
	}

	fmt.Println(age)
}