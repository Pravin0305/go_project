package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"prepaid-billing/internal/model"
)

type LSDataRepo struct {
	db *gorm.DB
}

func NewLSDataRepo(db *gorm.DB) *LSDataRepo {
	return &LSDataRepo{db: db}
}

func (r *LSDataRepo) ListByMeterID(ctx context.Context, meterID int64, fromInclusive *time.Time, limit int) ([]model.LSData, error) {
	q := r.db.WithContext(ctx).
		Where("meter_id = ?", meterID)

	if fromInclusive != nil {
		q = q.Where("interval_date_time >= ?", *fromInclusive)
	}

	if limit <= 0 {
		limit = 1000
	}

	var rows []model.LSData
	err := q.Order("interval_date_time asc").Limit(limit).Find(&rows).Error
	return rows, err
}

