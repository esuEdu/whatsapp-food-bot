package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

type Customer struct {
	ID      uuid.UUID
	Name    string
	Address string
	Phone   string
}

func NewCustomer(name, address, phone string) (*Customer, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("customer name cannot be empty")
	}

	return &Customer{
		ID:      uuid.New(),
		Name:    name,
		Address: address,
		Phone:   phone,
	}, nil
}

type UpdateCustomerInput struct {
	Name    *string
	Address *string
	Phone   *string
}

func (c *Customer) Update(input UpdateCustomerInput) error {
	if input.Name != nil {
		if strings.TrimSpace(*input.Name) == "" {
			return errors.New("customer name cannot be empty")
		}
		c.Name = *input.Name
	}
	if input.Address != nil {
		c.Address = *input.Address
	}
	if input.Phone != nil {
		c.Phone = *input.Phone
	}
	return nil
}
