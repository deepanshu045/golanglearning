package main

import (
	"fmt"
	"time"
)


func emailSender(myEmailChan chan int , done chan bool ){
	defer func() { <-done  }()

	for email:= range myEmailChan{
		fmt.Println(email)
		time.Sleep(time.Second)
	}


}

func main() {

	myEmailChan := make(chan int,3)
	done:= make(chan bool )
	
	go emailSender(myEmailChan, done)
	
	for i := 0; i <6; i++ {
		myEmailChan <- i
	}
	
	close(myEmailChan)
	
	done<- true



}