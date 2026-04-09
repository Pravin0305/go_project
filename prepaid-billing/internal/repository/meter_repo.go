package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"prepaid-billing/internal/model"
)

type MeterRepo struct {
	db *gorm.DB
}

func NewMeterRepo(db *gorm.DB) *MeterRepo {
	return &MeterRepo{db: db}
}

func (r *MeterRepo) GetByMeterID(ctx context.Context, meterID string) (*model.Meter, error) {
	meterID = strings.TrimSpace(meterID)
	var m model.Meter
	err := r.db.WithContext(ctx).First(&m, "meter_id = ?", meterID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *MeterRepo) UpdateConnectionStatus(ctx context.Context, tx *gorm.DB, meterDBID uint64, status string, reason *string, disconnectedAt *time.Time) error {
	if tx == nil {
		return ErrInvalidInput
	}

	updates := map[string]any{
		"connection_status": status,
		"disconnected_reason": reason,
		"disconnected_at": disconnectedAt,
	}

	res := tx.WithContext(ctx).
		Model(&model.Meter{}).
		Where("id = ?", meterDBID).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MeterRepo) SetConnectedByConsumerID(ctx context.Context, tx *gorm.DB, consumerID uint64) error {
	if tx == nil {
		return ErrInvalidInput
	}
	res := tx.WithContext(ctx).
		Model(&model.Meter{}).
		Where("consumer_id = ?", consumerID).
		Updates(map[string]any{
			"connection_status": "connected",
			"disconnected_reason": nil,
			"disconnected_at": nil,
		})
	return res.Error
}

