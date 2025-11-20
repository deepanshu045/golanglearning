package main

import "fmt"

const name string ="hello"

func main() {

	const name string = "golang"
	const na = "gol"
	const (
		port        = 2222
		host string = "localhost"
	)

	fmt.Println(name , na , port , host)
}