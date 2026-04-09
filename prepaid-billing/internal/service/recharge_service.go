package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"gorm.io/gorm"

	"prepaid-billing/internal/config"
	"prepaid-billing/internal/model"
	"prepaid-billing/internal/repository"
)

type RechargeService struct {
	db        *gorm.DB
	cfg       *config.Config
	consumers repository.ConsumerRepository
	meters    repository.MeterRepository
	recharges repository.RechargeRepository
	txns      repository.TransactionRepository
}

func NewRechargeService(
	db *gorm.DB,
	cfg *config.Config,
	consumers repository.ConsumerRepository,
	meters repository.MeterRepository,
	recharges repository.RechargeRepository,
	txns repository.TransactionRepository,
) *RechargeService {
	return &RechargeService{
		db:        db,
		cfg:       cfg,
		consumers: consumers,
		meters:    meters,
		recharges: recharges,
		txns:      txns,
	}
}

type RechargeResult struct {
	ConsumerID      uint64
	Amount          float64
	NewBalance      float64
	RazorpayOrderID string
	RechargeID      uint64
	TransactionID   uint64
}

// RechargeSimulate simulates Razorpay order creation + payment success.
// It credits the wallet, inserts into recharges, and inserts a credit transaction.
func (s *RechargeService) RechargeSimulate(ctx context.Context, consumerID uint64, amount float64) (*RechargeResult, error) {
	if amount <= 0 {
		return nil, repository.ErrInvalidInput
	}
	if s.cfg == nil || s.cfg.RazorpayKeyID == "" || s.cfg.RazorpayKeySecret == "" {
		return nil, fmt.Errorf("razorpay keys not configured in .env")
	}

	orderID := "order_sim_" + randomHex(8)

	var out RechargeResult
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		c, err := s.consumers.GetByIDForUpdate(ctx, tx, consumerID)
		if err != nil {
			return err
		}

		newBal := c.Balance + amount
		if err := s.consumers.UpdateBalance(ctx, tx, consumerID, newBal); err != nil {
			return err
		}

		// If previously disconnected due to insufficient balance, reconnect meters for this consumer.
		if err := s.meters.SetConnectedByConsumerID(ctx, tx, consumerID); err != nil {
			return err
		}

		rec := &model.Recharge{
			ConsumerID:      consumerID,
			RazorpayOrderID: orderID,
			Amount:          amount,
			Status:          "paid",
			CreatedAt:       time.Now().UTC(),
		}
		if err := s.recharges.Create(ctx, tx, rec); err != nil {
			return err
		}

		txn := &model.Transaction{
			ConsumerID: consumerID,
			Units:      nil,
			Amount:     amount,
			Balance:    newBal,
			Type:       model.TransactionTypeCredit,
			Meta:       []byte(fmt.Sprintf(`{"source":"recharge","order_id":"%s"}`, orderID)),
			CreatedAt:  time.Now().UTC(),
		}
		if err := s.txns.Create(ctx, tx, txn); err != nil {
			return err
		}

		out = RechargeResult{
			ConsumerID:      consumerID,
			Amount:          amount,
			NewBalance:      newBal,
			RazorpayOrderID: orderID,
			RechargeID:      rec.ID,
			TransactionID:   txn.ID,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *RechargeService) ListByConsumerID(ctx context.Context, consumerID uint64, limit int) ([]model.Recharge, error) {
	return s.recharges.ListByConsumerID(ctx, consumerID, limit)
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

