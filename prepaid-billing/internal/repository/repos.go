package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"prepaid-billing/internal/model"
)

type ConsumerRepository interface {
	GetByID(ctx context.Context, id uint64) (*model.Consumer, error)
	// GetByIDForUpdate locks the row for wallet update inside a DB transaction.
	GetByIDForUpdate(ctx context.Context, tx *gorm.DB, id uint64) (*model.Consumer, error)
	UpdateBalance(ctx context.Context, tx *gorm.DB, consumerID uint64, newBalance float64) error
}

type MeterRepository interface {
	GetByMeterID(ctx context.Context, meterID string) (*model.Meter, error)
	UpdateConnectionStatus(ctx context.Context, tx *gorm.DB, meterDBID uint64, status string, reason *string, disconnectedAt *time.Time) error
	SetConnectedByConsumerID(ctx context.Context, tx *gorm.DB, consumerID uint64) error
}

type TariffRepository interface {
	ListSlabsByLocation(ctx context.Context, location string) ([]model.TariffSlab, error)
	ReplaceSlabsForLocation(ctx context.Context, location string, slabs []model.TariffSlab) error
}

type LSDataRepository interface {
	// ListByMeterID returns interval rows ordered ascending by interval_date_time.
	ListByMeterID(ctx context.Context, meterID int64, fromInclusive *time.Time, limit int) ([]model.LSData, error)
}

type TransactionRepository interface {
	Create(ctx context.Context, tx *gorm.DB, t *model.Transaction) error
	ListByConsumerID(ctx context.Context, consumerID uint64, limit int) ([]model.Transaction, error)
	SumDebitUnitsSince(ctx context.Context, consumerID uint64, since time.Time) (float64, error)
}

type RechargeRepository interface {
	Create(ctx context.Context, tx *gorm.DB, r *model.Recharge) error
	ListByConsumerID(ctx context.Context, consumerID uint64, limit int) ([]model.Recharge, error)
}

