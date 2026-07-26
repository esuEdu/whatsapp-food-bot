package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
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
		Status:     db.OrderStatus(order.Status),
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

func (r *OrderRepository) List(ctx context.Context, limit, offset int32) ([]domain.Order, error) {
	queries := db.New(r.pool)
	rows, err := queries.ListOrders(ctx, db.ListOrdersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to fetch list of orders: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("no orders found")
	}

	orders := make([]domain.Order, len(rows))
	for i, row := range rows {
		orders[i] = domain.Order{
			ID:         row.ID,
			CustomerID: row.CustomerID,
			Status:     domain.OrderStatus(row.Status),
		}
	}

	return orders, nil
}

func (r *OrderRepository) Get(ctx context.Context, orderID string) (*domain.Order, error) {
	parsedID, err := uuid.Parse(orderID)
	if err != nil {
		return nil, fmt.Errorf("invalid order id format: %w", err)
	}

	queries := db.New(r.pool)
	rows, err := queries.GetOrderWithItems(ctx, parsedID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("order not found")
	}

	order := &domain.Order{
		ID:         rows[0].OrderID,
		CustomerID: rows[0].CustomerID,
		Status:     domain.OrderStatus(rows[0].Status),
		Items:      make([]domain.OrderItem, 0, len(rows)),
	}

	for _, row := range rows {
		priceFloat, err := row.UnitPrice.Float64Value()
		if err != nil {
			return nil, fmt.Errorf("failed to parse item unit price: %w", err)
		}

		item := domain.OrderItem{
			ID:         row.ItemID,
			MenuItemID: row.MenuItemID,
			Quantity:   int(row.Quantity),
			UnitPrice:  priceFloat.Float64,
		}

		order.Items = append(order.Items, item)
	}

	return order, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, orderID string, status domain.OrderStatus) error {
	if !status.Valid() {
		return fmt.Errorf("invalid order status: %q", status)
	}

	parsedID, err := uuid.Parse(orderID)
	if err != nil {
		return fmt.Errorf("invalid order id format: %w", err)
	}

	queries := db.New(r.pool)
	_, err = queries.UpdateOrderStatus(ctx, db.UpdateOrderStatusParams{
		ID:     parsedID,
		Status: db.OrderStatus(status),
	})
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	return nil
}
