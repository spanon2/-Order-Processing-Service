package service

import (
	"context"
	"order-service/internal/entity"

	"github.com/google/uuid"
)

type OrderService interface {
	CreateOrder(ctx context.Context, userID uuid.UUID, amount float64) (*entity.Order, error)
	GetOrder(ctx context.Context, id uuid.UUID) (*entity.Order, error)
	ProcessOrder(ctx context.Context, id uuid.UUID) error
}
