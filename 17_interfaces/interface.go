package main

import (
	"fmt"
	"math"
)

type Shape interface{
	area() float32
}

type Circle struct {
	r float32
}

func (c Circle) area() float32{
	return math.Pi*float32(math.Pow(float64(c.r),2.00))
}

type Reactangle struct {
	h, w float32
}
func (r Reactangle) area() float32{
	return r.h*r.w
}

func printArea(a Shape){
	
  fmt.Println(a.area())
}

func main() {


	newCircle:= Circle{r: 3.33}
    newRectangle:= Reactangle{h: 2.000 , w : 3.0000}


	printArea(newCircle)
	printArea(newRectangle) 

}