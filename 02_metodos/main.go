package main

import "fmt"

func main() {
	Go := Course{
		Name:   "Go desde Cero",
		Price:  12.34,
		IsFree: false,
		UserID: []uint{12, 56, 89},
		Classes: map[uint]string{
			1: "Introducción",
			2: "Variables",
			3: "Funciones",
			4: "Estructuras",
			5: "Interfaces",
			6: "Concurrencia",
			7: "Pruebas",
		},
	}

	//Go.PrintClasses()
	Go.ChangePrice(20.3)
	fmt.Println(Go.Price)
}
