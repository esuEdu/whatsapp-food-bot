package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

type Customer struct {
	Id      uuid.UUID
	Name    string
	Address string
	Phone   string
}

func NewCustomer(name, address, phone string) *Customer {
	return &Customer{
		Id:      uuid.New(),
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

func (c *Customer) Rename(newName string) error {
	if strings.TrimSpace(newName) == "" {
		return errors.New("name cannot be empty")
	}
	c.Name = newName
	return nil
}

func (c *Customer) Relocate(newAddress string) {
	c.Address = newAddress
}

func (c *Customer) UpdatePhone(newPhone string) {
	c.Phone = newPhone
}
