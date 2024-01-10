package service

import (
	"context"
	"log"
	"order-service/internal/entity"
	"order-service/internal/repository"
	"time"

	"github.com/google/uuid"
)

type orderService struct {
	orderRepo repository.OrderRepository
	kafkaProd KafkaProducer
}

// KafkaProducer - интерфейс для отправки сообщений в Kafka
type KafkaProducer interface {
	SendMessage(topic string, key, value []byte) error
}

func NewOrderService(orderRepo repository.OrderRepository, kafkaProd KafkaProducer) OrderService {
	return &orderService{
		orderRepo: orderRepo,
		kafkaProd: kafkaProd,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, userID uuid.UUID, amount float64) (*entity.Order, error) {
	order := &entity.Order{
		ID:         uuid.New(),
		UserID:     userID,
		Amount:     amount,
		Status:     entity.StatusCreated,
		CreatedAt:  time.Now().UTC(),
		ModifiedAt: time.Now().UTC(),
	}

	err := s.orderRepo.CreateOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	go func() {
		err := s.kafkaProd.SendMessage("orders", []byte(order.ID.String()), []byte("created"))
		if err != nil {
			log.Printf("Failed to send Kafka message: %v", err)
		}
	}()

	return order, nil
}

func (s *orderService) GetOrder(ctx context.Context, id uuid.UUID) (*entity.Order, error) {
	return s.orderRepo.GetOrderByID(ctx, id)
}

func (s *orderService) ProcessOrder(ctx context.Context, id uuid.UUID) error {
	return s.orderRepo.UpdateOrderStatus(ctx, id, entity.StatusProcessed)
}
