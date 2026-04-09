package service

import (
	"context"

	"prepaid-billing/internal/model"
	"prepaid-billing/internal/repository"
)

type RechargeListService struct {
	recharges repository.RechargeRepository
}

func NewRechargeListService(recharges repository.RechargeRepository) *RechargeListService {
	return &RechargeListService{recharges: recharges}
}

func (s *RechargeListService) ListByConsumerID(ctx context.Context, consumerID uint64, limit int) ([]model.Recharge, error) {
	return s.recharges.ListByConsumerID(ctx, consumerID, limit)
}

