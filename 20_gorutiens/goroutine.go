package main

import (
	"fmt"
	"sync"
)

func printVal(a int,w *sync.WaitGroup){
			
			fmt.Println(a);

			 w.Done()
		}

func main() {
	var wg sync.WaitGroup

	for i := range 10 {
		
		wg.Add(1)
		go printVal(i, &wg)
	}


	wg.Wait()
}