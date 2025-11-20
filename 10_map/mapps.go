package main

import (
	"fmt"
	"maps"
)

func main() {

	var m = map[string]int{"price": 2222, "id": 222}
	m1:= make(map[string]int)
	m1["price"]=2222
	m1["id"]=222

	m2:= map[string]bool{ "isChecked": false, "isTicket": true}
	// delete(m1, 0)
	// clear(m1)

	v , ok := m["id"]

	if ok {
		fmt.Println("all ok" ,v)
	}else {
		fmt.Print("not ok")
	}

	fmt.Println(m, m1, m2["isChecked"] , len(m2) )
	fmt.Println(maps.Equal(m1 , m))
}