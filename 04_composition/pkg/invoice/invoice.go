package invoice

import (
	"composition/pkg/customer"
	"composition/pkg/invoiceitem"
)

// Invoice is the struct of a invoice
type Invoice struct {
	country string
	city    string
	total   float64
	client  customer.Customer
	items   invoiceitem.Items
}

// SetTotal is the setter of Invoice.Total
func (i *Invoice) SetTotal() {
	i.total = i.items.Total()
}

// New returns a new Invoice
func New(country, city string, client customer.Customer, items invoiceitem.Items) Invoice {
	return Invoice{
		country: country,
		city:    city,
		total:   0.0,
		client:  client,
		items:   items,
	}
}
