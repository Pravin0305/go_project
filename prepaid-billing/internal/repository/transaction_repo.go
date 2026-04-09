package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"prepaid-billing/internal/model"
)

type TransactionRepo struct {
	db *gorm.DB
}

func NewTransactionRepo(db *gorm.DB) *TransactionRepo {
	return &TransactionRepo{db: db}
}

func (r *TransactionRepo) Create(ctx context.Context, tx *gorm.DB, t *model.Transaction) error {
	if tx == nil {
		tx = r.db
	}
	return tx.WithContext(ctx).Create(t).Error
}

func (r *TransactionRepo) ListByConsumerID(ctx context.Context, consumerID uint64, limit int) ([]model.Transaction, error) {
	if limit <= 0 {
		limit = 200
	}
	var rows []model.Transaction
	err := r.db.WithContext(ctx).
		Where("consumer_id = ?", consumerID).
		Order("created_at desc").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

func (r *TransactionRepo) SumDebitUnitsSince(ctx context.Context, consumerID uint64, since time.Time) (float64, error) {
	var sum *float64
	err := r.db.WithContext(ctx).
		Model(&model.Transaction{}).
		Select("sum(units)").
		Where("consumer_id = ? AND type = ? AND created_at >= ?", consumerID, model.TransactionTypeDebit, since).
		Scan(&sum).Error
	if err != nil {
		return 0, err
	}
	if sum == nil {
		return 0, nil
	}
	return *sum, nil
}

