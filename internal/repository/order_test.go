package repository_test

import (
	"context"
	"testing"

	"github.com/esuEdu/whatsapp-food-bot/internal/domain"
	"github.com/esuEdu/whatsapp-food-bot/internal/repository"
	"github.com/google/uuid"
)

func TestOrderRepository_Create(t *testing.T) {
	pool := newTestPool(t)
	customerRepo := repository.NewCustomerRepository(pool)
	menuRepo := repository.NewMenuRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	ctx := context.Background()

	customer, _ := domain.NewCustomer("Order Owner", "6 Test Rd", "+449999999999")
	if err := customerRepo.Create(ctx, customer); err != nil {
		t.Fatalf("seed customer: %v", err)
	}

	menuItem, _ := domain.NewMenuItem("Test Item", "desc", "", 5.00)
	if err := menuRepo.Create(ctx, menuItem); err != nil {
		t.Fatalf("seed menu item: %v", err)
	}

	t.Cleanup(func() {
		// order_items cascade-delete from orders; delete orders before customers/menu_items
		pool.Exec(ctx, "DELETE FROM orders WHERE customer_id = $1", customer.ID)
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id = $1", menuItem.ID)
		pool.Exec(ctx, "DELETE FROM customers WHERE id = $1", customer.ID)
	})

	orderItem, err := domain.NewOrderItem(uuid.Nil, menuItem.ID, 2, menuItem.Price)
	if err != nil {
		t.Fatalf("NewOrderItem: %v", err)
	}

	order, err := domain.NewOrder(customer.ID, []domain.OrderItem{*orderItem})
	if err != nil {
		t.Fatalf("NewOrder: %v", err)
	}

	if err := orderRepo.Create(ctx, order); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := orderRepo.Get(ctx, order.ID.String())
	if err != nil {
		t.Fatalf("Get after Create: %v", err)
	}
	if got.ID != order.ID {
		t.Errorf("order ID = %s, want %s", got.ID, order.ID)
	}
	if got.CustomerID != customer.ID {
		t.Errorf("customer ID = %s, want %s", got.CustomerID, customer.ID)
	}
	if len(got.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(got.Items))
	}
	if got.Items[0].Quantity != 2 {
		t.Errorf("quantity = %d, want 2", got.Items[0].Quantity)
	}
	if got.Items[0].UnitPrice != menuItem.Price {
		t.Errorf("unit price = %v, want %v", got.Items[0].UnitPrice, menuItem.Price)
	}
}

func TestOrderRepository_Get_InvalidUUID(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewOrderRepository(pool)

	_, err := repo.Get(context.Background(), "not-a-uuid")
	if err == nil {
		t.Fatal("expected error for invalid UUID, got nil")
	}
}

func TestOrderRepository_Get_NotFound(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewOrderRepository(pool)

	_, err := repo.Get(context.Background(), uuid.New().String())
	if err == nil {
		t.Fatal("expected error for missing order, got nil")
	}
}
