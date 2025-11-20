package main

import "fmt"

type customer struct {
	name  string
	phone string
}

func (c *customer) changeName(a string){
	c.name=a
}

type order struct {
	id       string
	status   string
	amount   int
	customer customer
}



func (o order) showAmount() int {
	return o.amount
}
func (o *order) changeAmount(a int) int{
	o.amount= a 
	return a
}
func main() {

	newCustomer := customer{
		name:  "john",
		phone: "3883999200200202",
	}

	newOrder := order{
		id:       "1",
		status:   "waiting",
		amount:   2000,
		customer: newCustomer,
	}

   newOrder.customer.changeName("hero")
   fmt.Println(newOrder)

}