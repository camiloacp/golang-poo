package main

import (
	"fmt"
	"strings"
)

type exampler interface {
	x()
}

// las interfaces vacias son utiles cuando no se sabe el tipo de dato que se va a recibir
func wrapper(i interface{}) {
	//fmt.Printf("Valor: %v, Tipo: %T\n", i, i)

	// v, ok := i.(string)
	// if ok {
	// 	fmt.Printf("\t%s\n", strings.ToUpper(v))
	// }

	switch v := i.(type) {
	case int:
		fmt.Println(v * 2)
	// case float64:
	// 	fmt.Println("Es un float64", v)
	case string:
		fmt.Printf("\t%s\n", strings.ToUpper(v))
	//case bool:
	//	fmt.Println("Es un bool", v)
	default:
		fmt.Printf("Valor: %v, Tipo: %T\n", i, i)
	}
}

func main() {
	// var e exampler
	// fmt.Printf("%T\n", e)
	wrapper(1)
	wrapper(3.2)
	wrapper("Camilo")
	wrapper(true)
}
