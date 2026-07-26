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

func TestOrderRepository_List(t *testing.T) {
	pool := newTestPool(t)
	customerRepo := repository.NewCustomerRepository(pool)
	menuRepo := repository.NewMenuRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	ctx := context.Background()

	customer, _ := domain.NewCustomer("List Owner", "7 Test Rd", "+448888888888")
	if err := customerRepo.Create(ctx, customer); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	menuItem, _ := domain.NewMenuItem("List Item", "desc", "", 3.00)
	if err := menuRepo.Create(ctx, menuItem); err != nil {
		t.Fatalf("seed menu item: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM orders WHERE customer_id = $1", customer.ID)
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id = $1", menuItem.ID)
		pool.Exec(ctx, "DELETE FROM customers WHERE id = $1", customer.ID)
	})

	newItem := func() domain.OrderItem {
		oi, _ := domain.NewOrderItem(uuid.Nil, menuItem.ID, 1, menuItem.Price)
		return *oi
	}
	order1, _ := domain.NewOrder(customer.ID, []domain.OrderItem{newItem()})
	order2, _ := domain.NewOrder(customer.ID, []domain.OrderItem{newItem()})

	_ = orderRepo.Create(ctx, order1)
	_ = orderRepo.Create(ctx, order2)

	orders, err := orderRepo.List(ctx, 100, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	found := make(map[uuid.UUID]bool)
	for _, o := range orders {
		found[o.ID] = true
	}
	if !found[order1.ID] {
		t.Errorf("order %s not found in List result", order1.ID)
	}
	if !found[order2.ID] {
		t.Errorf("order %s not found in List result", order2.ID)
	}
}

func TestOrderRepository_List_Pagination(t *testing.T) {
	pool := newTestPool(t)
	customerRepo := repository.NewCustomerRepository(pool)
	menuRepo := repository.NewMenuRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	ctx := context.Background()

	customer, _ := domain.NewCustomer("Paged Owner", "8 Test Rd", "+447777777777")
	if err := customerRepo.Create(ctx, customer); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	menuItem, _ := domain.NewMenuItem("Paged Item", "desc", "", 4.00)
	if err := menuRepo.Create(ctx, menuItem); err != nil {
		t.Fatalf("seed menu item: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM orders WHERE customer_id = $1", customer.ID)
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id = $1", menuItem.ID)
		pool.Exec(ctx, "DELETE FROM customers WHERE id = $1", customer.ID)
	})

	for range 3 {
		oi, _ := domain.NewOrderItem(uuid.Nil, menuItem.ID, 1, menuItem.Price)
		o, _ := domain.NewOrder(customer.ID, []domain.OrderItem{*oi})
		_ = orderRepo.Create(ctx, o)
	}

	page, err := orderRepo.List(ctx, 2, 0)
	if err != nil {
		t.Fatalf("List page: %v", err)
	}
	if len(page) != 2 {
		t.Fatalf("expected 2 orders with limit=2, got %d", len(page))
	}
}

func TestOrderRepository_UpdateStatus(t *testing.T) {
	pool := newTestPool(t)
	customerRepo := repository.NewCustomerRepository(pool)
	menuRepo := repository.NewMenuRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	ctx := context.Background()

	customer, _ := domain.NewCustomer("Status Owner", "9 Test Rd", "+446666666666")
	if err := customerRepo.Create(ctx, customer); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	menuItem, _ := domain.NewMenuItem("Status Item", "desc", "", 2.00)
	if err := menuRepo.Create(ctx, menuItem); err != nil {
		t.Fatalf("seed menu item: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM orders WHERE customer_id = $1", customer.ID)
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id = $1", menuItem.ID)
		pool.Exec(ctx, "DELETE FROM customers WHERE id = $1", customer.ID)
	})

	oi, _ := domain.NewOrderItem(uuid.Nil, menuItem.ID, 1, menuItem.Price)
	order, _ := domain.NewOrder(customer.ID, []domain.OrderItem{*oi})
	if err := orderRepo.Create(ctx, order); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// default status is pending
	got, err := orderRepo.Get(ctx, order.ID.String())
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Status != domain.OrderStatusPending {
		t.Errorf("initial status = %q, want %q", got.Status, domain.OrderStatusPending)
	}

	// transition to confirmed
	if err := orderRepo.UpdateStatus(ctx, order.ID.String(), domain.OrderStatusConfirmed); err != nil {
		t.Fatalf("UpdateStatus confirmed: %v", err)
	}
	got, _ = orderRepo.Get(ctx, order.ID.String())
	if got.Status != domain.OrderStatusConfirmed {
		t.Errorf("status after update = %q, want %q", got.Status, domain.OrderStatusConfirmed)
	}

	// transition through the full lifecycle
	for _, next := range []domain.OrderStatus{
		domain.OrderStatusPreparing,
		domain.OrderStatusReady,
		domain.OrderStatusDelivered,
	} {
		if err := orderRepo.UpdateStatus(ctx, order.ID.String(), next); err != nil {
			t.Fatalf("UpdateStatus %q: %v", next, err)
		}
	}
	got, _ = orderRepo.Get(ctx, order.ID.String())
	if got.Status != domain.OrderStatusDelivered {
		t.Errorf("final status = %q, want %q", got.Status, domain.OrderStatusDelivered)
	}
}

func TestOrderRepository_UpdateStatus_InvalidStatus(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewOrderRepository(pool)

	err := repo.UpdateStatus(context.Background(), uuid.New().String(), domain.OrderStatus("unknown"))
	if err == nil {
		t.Fatal("expected error for invalid status, got nil")
	}
}

func TestOrderRepository_Create_StatusDefaultsPending(t *testing.T) {
	pool := newTestPool(t)
	customerRepo := repository.NewCustomerRepository(pool)
	menuRepo := repository.NewMenuRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	ctx := context.Background()

	customer, _ := domain.NewCustomer("Default Status Owner", "10 Test Rd", "+445555555555")
	if err := customerRepo.Create(ctx, customer); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	menuItem, _ := domain.NewMenuItem("Default Status Item", "desc", "", 1.00)
	if err := menuRepo.Create(ctx, menuItem); err != nil {
		t.Fatalf("seed menu item: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM orders WHERE customer_id = $1", customer.ID)
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id = $1", menuItem.ID)
		pool.Exec(ctx, "DELETE FROM customers WHERE id = $1", customer.ID)
	})

	oi, _ := domain.NewOrderItem(uuid.Nil, menuItem.ID, 1, menuItem.Price)
	order, _ := domain.NewOrder(customer.ID, []domain.OrderItem{*oi})
	if err := orderRepo.Create(ctx, order); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := orderRepo.Get(ctx, order.ID.String())
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Status != domain.OrderStatusPending {
		t.Errorf("status = %q, want %q", got.Status, domain.OrderStatusPending)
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
