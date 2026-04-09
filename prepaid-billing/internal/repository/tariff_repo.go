package repository

import (
	"context"

	"gorm.io/gorm"

	"prepaid-billing/internal/model"
)

type TariffRepo struct {
	db *gorm.DB
}

func NewTariffRepo(db *gorm.DB) *TariffRepo {
	return &TariffRepo{db: db}
}

func (r *TariffRepo) ListSlabsByLocation(ctx context.Context, location string) ([]model.TariffSlab, error) {
	var slabs []model.TariffSlab
	err := r.db.WithContext(ctx).
		Where("location = ?", location).
		Order("slab_order asc").
		Find(&slabs).Error
	return slabs, err
}

// ReplaceSlabsForLocation replaces all slabs for a location atomically.
func (r *TariffRepo) ReplaceSlabsForLocation(ctx context.Context, location string, slabs []model.TariffSlab) error {
	if location == "" {
		return ErrInvalidInput
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("location = ?", location).Delete(&model.TariffSlab{}).Error; err != nil {
			return err
		}
		if len(slabs) == 0 {
			return nil
		}
		return tx.Create(&slabs).Error
	})
}

