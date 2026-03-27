package main

import "fmt"

type Person struct {
	Name string
	Age  uint
}

func NewPerson(name string, age uint) Person {
	return Person{name, age}
}

func (p Person) Great() {
	fmt.Println("Hello desde persona")
}

type Employee struct {
	Person
	Salary float64
}

func NewEmployee(name string, age uint, salary float64) Employee {
	return Employee{NewPerson(name, age), salary}
}

func (e Employee) Great() {
	fmt.Println("Hola desde empleado")
}

func (e Employee) Payroll() {
	fmt.Println(e.Salary * 0.9)
}

func main() {
	e := NewEmployee("Alejandro", 30, 1000000)
	fmt.Println(e.Name)
	fmt.Println(e.Age)
	e.Person.Great()
	e.Payroll()
	e.Great()
}
