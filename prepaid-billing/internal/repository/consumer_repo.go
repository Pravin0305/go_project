package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"prepaid-billing/internal/model"
)

type ConsumerRepo struct {
	db *gorm.DB
}

func NewConsumerRepo(db *gorm.DB) *ConsumerRepo {
	return &ConsumerRepo{db: db}
}

func (r *ConsumerRepo) GetByID(ctx context.Context, id uint64) (*model.Consumer, error) {
	var c model.Consumer
	err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *ConsumerRepo) GetByIDForUpdate(ctx context.Context, tx *gorm.DB, id uint64) (*model.Consumer, error) {
	if tx == nil {
		return nil, ErrInvalidInput
	}
	var c model.Consumer
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&c, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *ConsumerRepo) UpdateBalance(ctx context.Context, tx *gorm.DB, consumerID uint64, newBalance float64) error {
	if tx == nil {
		return ErrInvalidInput
	}
	res := tx.WithContext(ctx).
		Model(&model.Consumer{}).
		Where("id = ?", consumerID).
		Update("balance", newBalance)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

