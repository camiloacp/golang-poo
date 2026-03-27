package main

import "fmt"

type Course struct {
	Name    string
	Price   float64
	IsFree  bool
	UserID  []uint
	Classes map[uint]string
}

// Si necesito cambiar el precio, necesito que el metodo sea un puntero
func (c *Course) ChangePrice(price float64) {
	c.Price = price
}

// Se recomienda usar punteros asi no se haga una modificacion local de la estructura
func (c *Course) PrintClasses() {
	text := "Las Clases son: "
	for _, class := range c.Classes {
		text += class + ", "
	}
	fmt.Println(text[:len(text)-2])
}
