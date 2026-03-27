package main

import "fmt"

type Greeter interface {
	Great()
}

type Byer interface {
	Bye()
}

type GreeterByer interface {
	Greeter
	Byer
}

type Person struct {
	Name string
}

func (p Person) Great() {
	fmt.Printf("Hola soy %s", p.Name)
}

func (p Person) Bye() {
	fmt.Printf("Adios soy %s", p)
}

type Text string

func (t Text) Great() {
	fmt.Printf("Hola soy %s", t)
}

func (t Text) Bye() {
	fmt.Printf("Adios soy %s", t)
}

func GreatAndBye(gbs ...GreeterByer) {
	for _, gb := range gbs {
		gb.Great()
		gb.Bye()
		fmt.Printf("\t Valor: %v, Tipo: %T\n", gb, gb)
	}
}

func main() {
	p := Person{Name: "Alejandro"}
	//var t Text = "Camilo"

	//GreatAndBye(p, t)
	fmt.Println(p)
}
