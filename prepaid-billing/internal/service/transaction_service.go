package service

import (
	"context"

	"prepaid-billing/internal/model"
	"prepaid-billing/internal/repository"
)

type TransactionService struct {
	txns repository.TransactionRepository
}

func NewTransactionService(txns repository.TransactionRepository) *TransactionService {
	return &TransactionService{txns: txns}
}

func (s *TransactionService) ListByConsumerID(ctx context.Context, consumerID uint64, limit int) ([]model.Transaction, error) {
	return s.txns.ListByConsumerID(ctx, consumerID, limit)
}

