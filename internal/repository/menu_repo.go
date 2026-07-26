package repository

import (
	"context"
	"fmt"

	"github.com/esuEdu/whatsapp-food-bot/internal/db"
	"github.com/esuEdu/whatsapp-food-bot/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MenuItemRepository struct {
	pool *pgxpool.Pool
}

func NewMenuRepository(pool *pgxpool.Pool) *MenuItemRepository {
	return &MenuItemRepository{pool: pool}
}

func (r *MenuItemRepository) Create(ctx context.Context, item *domain.MenuItem) error {
	var price pgtype.Numeric
	if err := price.Scan(fmt.Sprintf("%.2f", item.Price)); err != nil {
		return fmt.Errorf("invalid unit price: %w", err)
	}

	queries := db.New(r.pool)
	_, err := queries.CreateMenuItem(ctx, db.CreateMenuItemParams{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Price:       price,
		Image:       item.Image,
	})
	if err != nil {
		return fmt.Errorf("failed to insert menu item: %w", err)
	}

	return nil
}

func (r *MenuItemRepository) Get(ctx context.Context, itemID string) (*domain.MenuItem, error) {
	parsedID, err := uuid.Parse(itemID)
	if err != nil {
		return nil, fmt.Errorf("invalid menu item id format: %w", err)
	}

	queries := db.New(r.pool)
	i, err := queries.GetMenuItemByID(ctx, parsedID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch menu item: %w", err)
	}

	floatVal, err := i.Price.Float64Value()
	if err != nil {
		return nil, fmt.Errorf("invalid unit price: %w", err)
	}

	price := floatVal.Float64

	item := &domain.MenuItem{
		ID:          i.ID,
		Name:        i.Name,
		Description: i.Description,
		Price:       price,
	}

	return item, nil
}

func (r *MenuItemRepository) List(ctx context.Context, limit, offset int32) ([]domain.MenuItem, error) {

	queries := db.New(r.pool)
	rows, err := queries.ListMenuItems(ctx, db.ListMenuItemsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch list of menu items: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("empty list")
	}

	var items []domain.MenuItem
	for _, item := range rows {

		floatVal, err := item.Price.Float64Value()
		if err != nil {
			return nil, fmt.Errorf("invalid unit price: %w", err)
		}

		price := floatVal.Float64

		i := domain.MenuItem{
			ID:          item.ID,
			Name:        item.Name,
			Description: item.Description,
			Price:       price,
			Image:       item.Image,
		}

		items = append(items, i)
	}

	return items, nil
}

func (r *MenuItemRepository) Update(ctx context.Context, item *domain.MenuItem) error {
	var price pgtype.Numeric
	if err := price.Scan(fmt.Sprintf("%.2f", item.Price)); err != nil {
		return fmt.Errorf("invalid unit price: %w", err)
	}

	queries := db.New(r.pool)
	_, err := queries.UpdateMenuItem(ctx, db.UpdateMenuItemParams{
		ID:          item.ID,
		Name:        &item.Name,
		Description: &item.Description,
		Price:       price,
		Image:       &item.Image,
	})
	if err != nil {
		return fmt.Errorf("failed to update menu item: %w", err)
	}

	return nil
}
