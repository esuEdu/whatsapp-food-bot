package repository_test

import (
	"context"
	"testing"

	"github.com/esuEdu/whatsapp-food-bot/internal/domain"
	"github.com/esuEdu/whatsapp-food-bot/internal/repository"
	"github.com/google/uuid"
)

func TestMenuItemRepository_Create(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewMenuRepository(pool)
	ctx := context.Background()

	item, err := domain.NewMenuItem("Pizza Margherita", "Classic pizza", "pizza.jpg", 12.50)
	if err != nil {
		t.Fatalf("NewMenuItem: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id = $1", item.ID)
	})

	if err := repo.Create(ctx, item); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.Get(ctx, item.ID.String())
	if err != nil {
		t.Fatalf("Get after Create: %v", err)
	}
	if got.Name != item.Name {
		t.Errorf("name = %q, want %q", got.Name, item.Name)
	}
	if got.Description != item.Description {
		t.Errorf("description = %q, want %q", got.Description, item.Description)
	}
	if got.Price != item.Price {
		t.Errorf("price = %v, want %v", got.Price, item.Price)
	}
}

func TestMenuItemRepository_Get_InvalidUUID(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewMenuRepository(pool)

	_, err := repo.Get(context.Background(), "not-a-uuid")
	if err == nil {
		t.Fatal("expected error for invalid UUID, got nil")
	}
}

func TestMenuItemRepository_Get_NotFound(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewMenuRepository(pool)

	_, err := repo.Get(context.Background(), uuid.New().String())
	if err == nil {
		t.Fatal("expected error for missing menu item, got nil")
	}
}

func TestMenuItemRepository_List(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewMenuRepository(pool)
	ctx := context.Background()

	item1, _ := domain.NewMenuItem("Burger", "Beef burger", "", 8.00)
	item2, _ := domain.NewMenuItem("Pasta", "Pasta carbonara", "", 10.00)
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id IN ($1, $2)", item1.ID, item2.ID)
	})

	_ = repo.Create(ctx, item1)
	_ = repo.Create(ctx, item2)

	items, err := repo.List(ctx, 100, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	found := make(map[uuid.UUID]bool)
	for _, i := range items {
		found[i.ID] = true
	}
	if !found[item1.ID] {
		t.Errorf("item %s not found in List result", item1.ID)
	}
	if !found[item2.ID] {
		t.Errorf("item %s not found in List result", item2.ID)
	}
}

func TestMenuItemRepository_List_Pagination(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewMenuRepository(pool)
	ctx := context.Background()

	// Use names that sort predictably (A < B < C)
	itemA, _ := domain.NewMenuItem("ZZZ-Pagination-A", "", "", 1.00)
	itemB, _ := domain.NewMenuItem("ZZZ-Pagination-B", "", "", 2.00)
	itemC, _ := domain.NewMenuItem("ZZZ-Pagination-C", "", "", 3.00)
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id IN ($1, $2, $3)", itemA.ID, itemB.ID, itemC.ID)
	})

	_ = repo.Create(ctx, itemA)
	_ = repo.Create(ctx, itemB)
	_ = repo.Create(ctx, itemC)

	// Fetch only the last 2 items sorted by name (our ZZZ- prefix puts them at the end)
	page, err := repo.List(ctx, 2, 1)
	if err != nil {
		t.Fatalf("List page 2: %v", err)
	}
	if len(page) != 2 {
		t.Fatalf("expected 2 items, got %d", len(page))
	}
}

func TestMenuItemRepository_Update(t *testing.T) {
	pool := newTestPool(t)
	repo := repository.NewMenuRepository(pool)
	ctx := context.Background()

	item, _ := domain.NewMenuItem("Salad", "Garden salad", "", 6.00)
	if err := repo.Create(ctx, item); err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM menu_items WHERE id = $1", item.ID)
	})

	item.Name = "Caesar Salad"
	item.Price = 7.50
	if err := repo.Update(ctx, item); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := repo.Get(ctx, item.ID.String())
	if err != nil {
		t.Fatalf("Get after Update: %v", err)
	}
	if got.Name != "Caesar Salad" {
		t.Errorf("name = %q, want %q", got.Name, "Caesar Salad")
	}
	if got.Price != 7.50 {
		t.Errorf("price = %v, want %v", got.Price, 7.50)
	}
}
