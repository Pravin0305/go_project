package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"prepaid-billing/internal/billing"
	"prepaid-billing/internal/model"
	"prepaid-billing/internal/repository"
)

type ProcessingService struct {
	db        *gorm.DB
	meters    repository.MeterRepository
	consumers repository.ConsumerRepository
	tariffs   repository.TariffRepository
	ls        repository.LSDataRepository
	txns      repository.TransactionRepository
}

func NewProcessingService(
	db *gorm.DB,
	meters repository.MeterRepository,
	consumers repository.ConsumerRepository,
	tariffs repository.TariffRepository,
	ls repository.LSDataRepository,
	txns repository.TransactionRepository,
) *ProcessingService {
	return &ProcessingService{
		db:        db,
		meters:    meters,
		consumers: consumers,
		tariffs:   tariffs,
		ls:        ls,
		txns:      txns,
	}
}

type ProcessResult struct {
	MeterID          string
	ConsumerID       uint64
	Location         string
	ProcessedRecords int
	TotalUnits       float64
	TotalAmount      float64
	StartingBalance  float64
	EndingBalance    float64
	StoppedReason    string // "", "insufficient_balance"
}

// ProcessConsumption processes ls_data rows for a meter_id.
// Deduction is done per 15-min interval: units = kw_import * 0.25
// Progressive slabs are applied using cumulative units in the current month (based on debit txns).
// Wallet is never allowed to go negative; stops when balance is insufficient.
func (s *ProcessingService) ProcessConsumption(ctx context.Context, meterID string, fromInclusive *time.Time, limit int) (*ProcessResult, error) {
	if meterID == "" {
		return nil, repository.ErrInvalidInput
	}

	m, err := s.meters.GetByMeterID(ctx, meterID)
	if err != nil {
		return nil, err
	}

	// Your ls_data.meter_id is integer and matches meters.id in your DB (see screenshot).
	// So we query ls_data using meters.id.
	rows, err := s.ls.ListByMeterID(ctx, int64(m.ID), fromInclusive, limit)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return &ProcessResult{
			MeterID:          meterID,
			ConsumerID:       m.ConsumerID,
			ProcessedRecords: 0,
			TotalUnits:       0,
			TotalAmount:      0,
			StoppedReason:    "",
		}, nil
	}

	var out ProcessResult
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c, err := s.consumers.GetByIDForUpdate(ctx, tx, m.ConsumerID)
		if err != nil {
			return err
		}

		slabs, err := s.tariffs.ListSlabsByLocation(ctx, c.Location)
		if err != nil {
			return err
		}
		if len(slabs) == 0 {
			return fmt.Errorf("no tariff slabs for location %q", c.Location)
		}

		monthStart := time.Date(time.Now().UTC().Year(), time.Now().UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
		cumUnits, err := s.txns.SumDebitUnitsSince(ctx, c.ID, monthStart)
		if err != nil {
			return err
		}

		startBal := c.Balance
		bal := c.Balance

		var processed int
		var totalUnits float64
		var totalAmount float64
		stopped := ""

		for _, r := range rows {
			intervalUnits := r.KwImport * 0.25
			if intervalUnits <= 0 {
				continue
			}

			nextCum := cumUnits + intervalUnits
			charge, err := billing.IncrementalCost(cumUnits, nextCum, slabs)
			if err != nil {
				return err
			}

			if charge <= 0 {
				cumUnits = nextCum
				processed++
				totalUnits += intervalUnits
				continue
			}

			if bal < charge {
				stopped = "insufficient_balance"

				// Simulated relay disconnect in DB.
				reason := "insufficient_balance"
				now := time.Now().UTC()
				_ = s.meters.UpdateConnectionStatus(ctx, tx, m.ID, "disconnected", &reason, &now)
				break
			}

			bal -= charge
			cumUnits = nextCum
			processed++
			totalUnits += intervalUnits
			totalAmount += charge

			u := intervalUnits
			rate := 0.0
			if u > 0 {
				rate = charge / u
			}

			metaBytes, _ := json.Marshal(map[string]any{
				"source": "ls_data",
				"ls_id":  r.ID,
				"rate":   rate,
			})
			txn := &model.Transaction{
				ConsumerID: c.ID,
				Units:      &u,
				Amount:     charge,
				Balance:    bal,
				Type:       model.TransactionTypeDebit,
				Meta:       metaBytes,
				CreatedAt:  time.Now().UTC(),
			}
			if err := s.txns.Create(ctx, tx, txn); err != nil {
				return err
			}

			// Disconnect immediately if balance reaches exactly 0 after deduction.
			if bal == 0 {
				reason := "balance_zero"
				now := time.Now().UTC()
				if err := s.meters.UpdateConnectionStatus(ctx, tx, m.ID, "disconnected", &reason, &now); err != nil {
					return err
				}
				stopped = "insufficient_balance"
				break
			}
		}

		if err := s.consumers.UpdateBalance(ctx, tx, c.ID, bal); err != nil {
			return err
		}

		out = ProcessResult{
			MeterID:          meterID,
			ConsumerID:       c.ID,
			Location:         c.Location,
			ProcessedRecords: processed,
			TotalUnits:       totalUnits,
			TotalAmount:      totalAmount,
			StartingBalance:  startBal,
			EndingBalance:    bal,
			StoppedReason:    stopped,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

