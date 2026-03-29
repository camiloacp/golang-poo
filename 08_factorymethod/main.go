package main

import "fmt"

type PayMethod interface {
	Pay()
}

type Paypal struct{}
type Cash struct{}
type CreditCard struct{}

func (p Paypal) Pay() {
	fmt.Println("Paying with Paypal")
}

func (c Cash) Pay() {
	fmt.Println("Paying with Cash")
}

func (c CreditCard) Pay() {
	fmt.Println("Paying with Credit Card")
}

func Factory(method uint) PayMethod {
	switch method {
	case 1:
		return Paypal{}
	case 2:
		return Cash{}
	case 3:
		return CreditCard{}
	default:
		return nil
	}
}

func main() {
	var method uint
	fmt.Println("Ingrese el metodo de pago: ")
	fmt.Println("\t1. Paypal \t2. Cash \t3. Credit Card")
	_, err := fmt.Scanln(&method)
	if err != nil {
		panic("Debe ingresar un metodo de pago valido")
	}

	if method > 3 {
		panic("Debe ingresar un metodo de pago valido")
	}

	payMethod := Factory(method)
	payMethod.Pay()
}
