package order

import (
	"errors"

	"github.com/amdi24/addis-eats-api/internal/delivery"
	"github.com/amdi24/addis-eats-api/internal/menu"
)

var ErrEmptyOrder = errors.New("order has no items")

type Order struct {
	Items []menu.Dish
	Area  string
}

func (o *Order) AddItem(dish menu.Dish) {
	o.Items = append(o.Items, dish)
}

func (o Order) SubtotalSantim() int {
	total := 0

	for _, dish := range o.Items {
		total += dish.PriceSantim
	}

	return total
}

func (o Order) TotalSantim() int {
	subtotal := o.SubtotalSantim()
	fee := delivery.FeeForArea(o.Area, subtotal)

	return subtotal + fee
}

func (o Order) Validate() error {
	if len(o.Items) == 0 {
		return ErrEmptyOrder
	}

	return nil
}
