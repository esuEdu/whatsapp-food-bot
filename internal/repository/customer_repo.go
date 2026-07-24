package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/esuEdu/whatsapp-food-bot/internal/db"
	"github.com/esuEdu/whatsapp-food-bot/internal/domain"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

func (r *OrderRepository) Create(ctx context.Context, order *domain.Order) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := db.New(r.pool).WithTx(tx)

	_, err = qtx.CreateOrder(ctx, db.CreateOrderParams{
		ID:         order.ID,
		CustomerID: order.CustomerID,
	})
	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}

	itemsParams := make([]db.CreateOrderItemsParams, len(order.Items))
	for i, item := range order.Items {

		var unitPrice pgtype.Numeric
		if err := unitPrice.Scan(fmt.Sprintf("%.2f", item.UnitPrice)); err != nil {
			return fmt.Errorf("invalid unit price: %w", err)
		}

		itemsParams[i] = db.CreateOrderItemsParams{
			ID:         item.ID,
			OrderID:    order.ID,
			MenuItemID: item.MenuItemID,
			Quantity:   int32(item.Quantity),
			UnitPrice:  unitPrice,
		}
	}

	_, err = qtx.CreateOrderItems(ctx, itemsParams)
	if err != nil {
		return fmt.Errorf("failed to insert order items: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
