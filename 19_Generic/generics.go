package main

import "fmt"

func printElement[T int | string](a []T) {
	for _, v := range a {
		fmt.Println(v)
	}
}

type stack[T int | string | bool] struct{
	elements []T
}


func main() {

	nu:= []int{1,3 ,4 ,6}
	st:= []string{"helo", "not hello" , "sorry"}

	printElement(st)
	printElement(nu)

	newStack := stack[string]{
		elements: []string{"hello " , "zero" , "sexy"},
	}

	fmt.Println(newStack)

}