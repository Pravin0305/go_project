package repository

import (
	"context"

	"gorm.io/gorm"

	"prepaid-billing/internal/model"
)

type RechargeRepo struct {
	db *gorm.DB
}

func NewRechargeRepo(db *gorm.DB) *RechargeRepo {
	return &RechargeRepo{db: db}
}

func (r *RechargeRepo) Create(ctx context.Context, tx *gorm.DB, rec *model.Recharge) error {
	if tx == nil {
		tx = r.db
	}
	return tx.WithContext(ctx).Create(rec).Error
}

func (r *RechargeRepo) ListByConsumerID(ctx context.Context, consumerID uint64, limit int) ([]model.Recharge, error) {
	if limit <= 0 {
		limit = 200
	}
	var rows []model.Recharge
	err := r.db.WithContext(ctx).
		Where("consumer_id = ?", consumerID).
		Order("created_at desc").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

