package model

import "time"

type Recharge struct {
	ID             uint64    `gorm:"column:id;primaryKey"`
	ConsumerID     uint64    `gorm:"column:consumer_id;not null;index"`
	RazorpayOrderID string    `gorm:"column:razorpay_order_id;size:255"`
	Amount         float64   `gorm:"column:amount;type:numeric(18,4);not null"`
	Status         string    `gorm:"column:status;size:32;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (Recharge) TableName() string { return "recharges" }

