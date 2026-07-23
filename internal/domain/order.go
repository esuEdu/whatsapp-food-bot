package domain

import (
	"errors"

	"github.com/google/uuid"
)

type OrderItem struct {
	MenuItemId uuid.UUID
	Quantity   int
	UnitPrice  float64
}

type Order struct {
	Id         uuid.UUID
	CustomerId uuid.UUID
	Items      []OrderItem
}

func NewOrder(customerID uuid.UUID, items []OrderItem) (*Order, error) {
	if len(items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	return &Order{
		Id:         uuid.New(),
		CustomerId: customerID,
		Items:      items,
	}, nil
}
