package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

type MenuItem struct {
	ID          uuid.UUID
	Name        string
	Description string
	Price       float64
	Image       string
}

func NewMenuItem(name, desc, image string, price float64) (*MenuItem, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("menu item name cannot be empty")
	}
	if price < 0 {
		return nil, errors.New("price cannot be negative")
	}

	return &MenuItem{
		ID:          uuid.New(),
		Name:        name,
		Description: desc,
		Price:       price,
		Image:       image,
	}, nil
}

type UpdateMenuItemInput struct {
	Name        *string
	Description *string
	Price       *float64
	Image       *string
}

func (m *MenuItem) Update(input UpdateMenuItemInput) error {
	if input.Name != nil {
		if strings.TrimSpace(*input.Name) == "" {
			return errors.New("menu item name cannot be empty")
		}
		m.Name = *input.Name
	}
	if input.Description != nil {
		m.Description = *input.Description
	}
	if input.Price != nil {
		if *input.Price < 0 {
			return errors.New("price cannot be negative")
		}
		m.Price = *input.Price
	}
	if input.Image != nil {
		m.Image = *input.Image
	}
	return nil
}
