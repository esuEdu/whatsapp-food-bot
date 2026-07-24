package domain

import (
	"errors"

	"github.com/google/uuid"
)

type OrderItem struct {
	ID         uuid.UUID
	OrderID    uuid.UUID
	MenuItemID uuid.UUID
	Quantity   int
	UnitPrice  float64 // Locked-in historical price at purchase time
}

func NewOrderItem(orderID, menuItemID uuid.UUID, quantity int, unitPrice float64) (*OrderItem, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than zero")
	}
	if unitPrice < 0 {
		return nil, errors.New("unit price cannot be negative")
	}

	return &OrderItem{
		ID:         uuid.New(),
		OrderID:    orderID,
		MenuItemID: menuItemID,
		Quantity:   quantity,
		UnitPrice:  unitPrice,
	}, nil
}

func (item OrderItem) Subtotal() float64 {
	return float64(item.Quantity) * item.UnitPrice
}
