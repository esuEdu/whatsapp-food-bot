package repository

import (
	"context"
	"fmt"

	"github.com/esuEdu/whatsapp-food-bot/internal/db"
	"github.com/esuEdu/whatsapp-food-bot/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CustomerRepository struct {
	pool *pgxpool.Pool
}

func NewCustomerRepository(pool *pgxpool.Pool) *CustomerRepository {
	return &CustomerRepository{pool: pool}
}

func (r *CustomerRepository) Create(ctx context.Context, customer *domain.Customer) error {
	queries := db.New(r.pool)
	_, err := queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:      customer.ID,
		Name:    customer.Name,
		Address: customer.Address,
		Phone:   customer.Phone,
	})
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	return nil
}

func (r *CustomerRepository) GetByPhone(ctx context.Context, phone string) (*domain.Customer, error) {
	queries := db.New(r.pool)
	c, err := queries.GetCustomerByPhone(ctx, phone)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch customer by phone: %w", err)
	}

	return &domain.Customer{
		ID:      c.ID,
		Name:    c.Name,
		Address: c.Address,
		Phone:   c.Phone,
	}, nil
}

func (r *CustomerRepository) Get(ctx context.Context, customerID string) (*domain.Customer, error) {
	parsedID, err := uuid.Parse(customerID)
	if err != nil {
		return nil, fmt.Errorf("invalid customer id format: %w", err)
	}

	queries := db.New(r.pool)
	c, err := queries.GetCustomerByID(ctx, parsedID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch customer: %w", err)
	}

	customer := &domain.Customer{
		ID:      c.ID,
		Name:    c.Name,
		Address: c.Address,
		Phone:   c.Phone,
	}

	return customer, nil
}

func (r *CustomerRepository) List(ctx context.Context, limit, offset int32) ([]domain.Customer, error) {

	queries := db.New(r.pool)
	rows, err := queries.ListCustomers(ctx, db.ListCustomersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch list of customer: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("customer not found")
	}

	var customers []domain.Customer
	for _, row := range rows {
		c := domain.Customer{
			ID:      row.ID,
			Name:    row.Name,
			Address: row.Address,
			Phone:   row.Phone,
		}
		customers = append(customers, c)
	}

	return customers, nil
}

func (r *CustomerRepository) Update(ctx context.Context, customer *domain.Customer) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := db.New(r.pool).WithTx(tx)

	_, err = qtx.UpdateCustomer(ctx, db.UpdateCustomerParams{
		ID:      customer.ID,
		Name:    &customer.Name,
		Address: &customer.Address,
		Phone:   &customer.Phone,
	})
	if err != nil {
		return fmt.Errorf("failed to update customer: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
