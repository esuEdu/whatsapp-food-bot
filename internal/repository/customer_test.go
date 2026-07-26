package repository_test

import (
	"context"
	"os"
	"testing"

	"github.com/esuEdu/whatsapp-food-bot/internal/domain"
	"github.com/esuEdu/whatsapp-food-bot/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// newTestPool connects to the database specified by TEST_DATABASE_URL,
// skipping the test if the variable is not set.
func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set, skipping integration test")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect to test db: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestCustomerRepository_Create(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewCustomerRepository(pool)
	ctx := context.Background()

	customer, err := domain.NewCustomer("Alice", "1 Baker St", "+441234567890")
	if err != nil {
		t.Fatalf("NewCustomer: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM customers WHERE id = $1", customer.ID)
	})

	if err := repo.Create(ctx, customer); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.Get(ctx, customer.ID.String())
	if err != nil {
		t.Fatalf("Get after Create: %v", err)
	}
	if got.Name != customer.Name {
		t.Errorf("name = %q, want %q", got.Name, customer.Name)
	}
	if got.Address != customer.Address {
		t.Errorf("address = %q, want %q", got.Address, customer.Address)
	}
	if got.Phone != customer.Phone {
		t.Errorf("phone = %q, want %q", got.Phone, customer.Phone)
	}
}

func TestCustomerRepository_Get_InvalidUUID(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewCustomerRepository(pool)

	_, err := repo.Get(context.Background(), "not-a-uuid")
	if err == nil {
		t.Fatal("expected error for invalid UUID, got nil")
	}
}

func TestCustomerRepository_Get_NotFound(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewCustomerRepository(pool)

	_, err := repo.Get(context.Background(), uuid.New().String())
	if err == nil {
		t.Fatal("expected error for missing customer, got nil")
	}
}

func TestCustomerRepository_List(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewCustomerRepository(pool)
	ctx := context.Background()

	c1, _ := domain.NewCustomer("Bob", "2 Baker St", "+441111111111")
	c2, _ := domain.NewCustomer("Carol", "3 Baker St", "+442222222222")
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM customers WHERE id IN ($1, $2)", c1.ID, c2.ID)
	})

	_ = repo.Create(ctx, c1)
	_ = repo.Create(ctx, c2)

	customers, err := repo.List(ctx, 100, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	found := make(map[uuid.UUID]bool)
	for _, c := range customers {
		found[c.ID] = true
	}
	if !found[c1.ID] {
		t.Errorf("customer %s not found in List result", c1.ID)
	}
	if !found[c2.ID] {
		t.Errorf("customer %s not found in List result", c2.ID)
	}
}

func TestCustomerRepository_Update(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewCustomerRepository(pool)
	ctx := context.Background()

	customer, _ := domain.NewCustomer("Dave", "4 Baker St", "+443333333333")
	if err := repo.Create(ctx, customer); err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM customers WHERE id = $1", customer.ID)
	})

	customer.Name = "Dave Updated"
	customer.Address = "99 New St"
	if err := repo.Update(ctx, customer); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := repo.Get(ctx, customer.ID.String())
	if err != nil {
		t.Fatalf("Get after Update: %v", err)
	}
	if got.Name != "Dave Updated" {
		t.Errorf("name = %q, want %q", got.Name, "Dave Updated")
	}
	if got.Address != "99 New St" {
		t.Errorf("address = %q, want %q", got.Address, "99 New St")
	}
}
