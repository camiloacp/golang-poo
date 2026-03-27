package main

import "fmt"

type Course struct {
	Name    string
	Price   float64
	IsFree  bool
	UserID  []uint
	Classes map[uint]string
}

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

	css := Course{
		Name:   "CSS desde Cero",
		IsFree: true,
	}

	js := Course{}
	js.Name = "JavaScript"
	js.UserID = []uint{1, 34, 67}

	fmt.Println(Go.Name)
	fmt.Println(Go.Price)
	fmt.Println(Go.IsFree)
	fmt.Println(Go.UserID)
	fmt.Println(Go.Classes)

	fmt.Printf("%+v\n", css)
	fmt.Printf("%+v", js)
}
