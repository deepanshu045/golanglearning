package main

import (
	"fmt"
	"time"
)
func main(){

	switch time.Now().Weekday(){
	case time.Sunday , time.Saturday:

		fmt.Println("Its a weekday ")
	
	default :
	   fmt.Println("it's a workday")

	}


	check:= func ( i interface{}){

		switch i.(type){
		case int : 
			fmt.Println("its an interger")
		case string :
			fmt.Println("its a string")
		default :
			fmt.Println("its of different type")
		}
	   
	     

	}
	check("sskdk")

}