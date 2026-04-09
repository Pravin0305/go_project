package model

import (
	"time"
)

type Consumer struct {
	ID        uint64         `gorm:"column:id;primaryKey"`
	Name      string         `gorm:"column:name;size:255;not null"`
	Location  string         `gorm:"column:location;size:100;not null;index"`
	Balance   float64        `gorm:"column:balance;type:numeric(18,4);not null;default:0"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime"`
}

func (Consumer) TableName() string { return "consumers" }

