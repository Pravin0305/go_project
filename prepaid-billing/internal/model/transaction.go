package model

import "time"

type TransactionType string

const (
	TransactionTypeCredit TransactionType = "credit"
	TransactionTypeDebit  TransactionType = "debit"
)

type Transaction struct {
	ID         uint64          `gorm:"column:id;primaryKey"`
	ConsumerID uint64          `gorm:"column:consumer_id;not null;index"`
	Units      *float64        `gorm:"column:units;type:numeric(18,4)"`
	Amount     float64         `gorm:"column:amount;type:numeric(18,4);not null"`
	Balance    float64         `gorm:"column:balance;type:numeric(18,4);not null"`
	Type       TransactionType `gorm:"column:type;type:txn_type;not null"`
	Meta       []byte          `gorm:"column:meta;type:jsonb"`
	CreatedAt  time.Time       `gorm:"column:created_at;autoCreateTime"`
}

func (Transaction) TableName() string { return "transactions" }

