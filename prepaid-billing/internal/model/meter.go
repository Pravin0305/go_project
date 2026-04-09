package model

import "time"

type Meter struct {
	ID         uint64    `gorm:"column:id;primaryKey"`
	MeterID    string    `gorm:"column:meter_id;size:64;uniqueIndex;not null"`
	ConsumerID uint64    `gorm:"column:consumer_id;not null;index"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`

	ConnectionStatus   string     `gorm:"column:connection_status;size:20;not null;default:connected"`
	DisconnectedReason *string    `gorm:"column:disconnected_reason;size:255"`
	DisconnectedAt     *time.Time `gorm:"column:disconnected_at"`
}

func (Meter) TableName() string { return "meters" }

