package main

import "fmt"

type dt string

const (
	host dt = "localhost"
	user    = "userr"
)

func main() {
	fmt.Println(host)
}