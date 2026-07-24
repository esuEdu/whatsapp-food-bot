package domain

import (
	"errors"

	"github.com/google/uuid"
)

type Order struct {
	ID         uuid.UUID
	CustomerID uuid.UUID
	Items      []OrderItem
}

func NewOrder(customerID uuid.UUID, items []OrderItem) (*Order, error) {
	if customerID == uuid.Nil {
		return nil, errors.New("order must belong to a valid customer")
	}
	if len(items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	return &Order{
		ID:         uuid.New(),
		CustomerID: customerID,
		Items:      items,
	}, nil
}

func (o *Order) Total() float64 {
	var total float64
	for _, item := range o.Items {
		total += item.Subtotal()
	}
	return total
}
