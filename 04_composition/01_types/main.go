package main

import "fmt"

type course struct {
	name string
}

func (c course) Print() {
	fmt.Printf("%+v\n", c)
}

// Declaracion de alias
type myAlias = course

// Definicion de tipo
type newCourse course

type newBool bool

// Metodo para newBool
func (b newBool) String() string {
	if b {
		return "Verdadero"
	}
	return "Falso"
}

func main() {
	// c := myAlias{name: "Go"}
	// c.Print()
	// fmt.Printf("El tipo es %T\n", c)
	var b newBool = true
	fmt.Println(b.String())
}

