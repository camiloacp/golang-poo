package main

import (
	"composition/pkg/customer"
	"composition/pkg/invoice"
	"composition/pkg/invoiceitem"
	"fmt"
)

func main() {
	i := invoice.New(
		"Colombia",
		"Popayan",
		customer.New(
			"John Doe",
			"123 Main St",
			"1234567890"),
		invoiceitem.NewItems(
			invoiceitem.New(1, "Curso de Go", 100.0),
			invoiceitem.New(2, "Curso de Poo con Go", 200.0),
			invoiceitem.New(3, "Curso de Testing con Go", 300.0),
		),
	)
	i.SetTotal()
	fmt.Printf("%+v\n", i)
}
