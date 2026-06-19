package main

import "fmt"


type Payment interface {
	Pay(amount float64) string
}

type PayPal struct {
}

func (p *PayPal) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f using Paypal", amount)
}

type CreditCard struct {
}

func (c *CreditCard) Pay(amount float64) string {

	return fmt.Sprintf("Paid $%.2f using Credit Card", amount)
}

// if new payment introduced we dont need to write only new struct and method
// it should follow the above interface method
// and we need add one more case condition for new payment system
// since we dont modify the original code and is loosley coupled 

func NewPayment(paymentType string) (Payment, error) {

	switch paymentType {

	case "paypal":
		return &PayPal{}, nil
	case "creditcard":
		return &CreditCard{}, nil

	default:
		return nil, fmt.Errorf("unknown payment method: %s", paymentType)
	}

}

func main() {

	paymentMethod, _ := NewPayment("paypal")

	fmt.Println(paymentMethod.Pay(23))

	paymentMethod, _ = NewPayment("creditcard")

	fmt.Println(paymentMethod.Pay(56))

}


// without using factory pattern we will use only structs
// and it is tightly coupled inorder to call method for each object 
// we need to create constructer for each struct and this will expand code


