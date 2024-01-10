package repository

import (
	"context"
	"order-service/internal/entity"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type orderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) CreateOrder(ctx context.Context, order *entity.Order) error {
	query := `INSERT INTO orders (id, user_id, amount, status, created_at, modified_at)
              VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(ctx, query, order.ID, order.UserID, order.Amount, order.Status, order.CreatedAt, order.ModifiedAt)
	return err
}

func (r *orderRepository) GetOrderByID(ctx context.Context, id uuid.UUID) (*entity.Order, error) {
	query := `SELECT id, user_id, amount, status, created_at, modified_at FROM orders WHERE id = $1`
	row := r.db.QueryRow(ctx, query, id)
	order := &entity.Order{}
	err := row.Scan(&order.ID, &order.UserID, &order.Amount, &order.Status, &order.CreatedAt, &order.ModifiedAt)
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *orderRepository) UpdateOrderStatus(ctx context.Context, id uuid.UUID, status entity.OrderStatus) error {
	query := `UPDATE orders SET status = $1, modified_at = NOW() WHERE id = $2`
	_, err := r.db.Exec(ctx, query, status, id)
	return err
}
