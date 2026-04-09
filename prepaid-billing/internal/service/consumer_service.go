package service

import (
	"context"

	"prepaid-billing/internal/model"
	"prepaid-billing/internal/repository"
)

type ConsumerService struct {
	consumers repository.ConsumerRepository
}

func NewConsumerService(consumers repository.ConsumerRepository) *ConsumerService {
	return &ConsumerService{consumers: consumers}
}

func (s *ConsumerService) GetByID(ctx context.Context, consumerID uint64) (*model.Consumer, error) {
	return s.consumers.GetByID(ctx, consumerID)
}

func (s *ConsumerService) GetBalance(ctx context.Context, consumerID uint64) (float64, error) {
	c, err := s.consumers.GetByID(ctx, consumerID)
	if err != nil {
		return 0, err
	}
	return c.Balance, nil
}

