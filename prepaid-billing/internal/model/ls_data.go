package model

import (
	"time"
)

// LSData maps to existing table ls_data (15-min interval readings).
// Column names are based on your pgAdmin screenshot.
type LSData struct {
	ID               uint64    `gorm:"column:id;primaryKey"`
	MeterID          int64     `gorm:"column:meter_id;not null;index"`
	SurveyDate       time.Time `gorm:"column:survey_date;type:date"`
	IntervalNumber   int       `gorm:"column:interval_number"`
	IntervalDateTime time.Time `gorm:"column:interval_date_time"`

	VoltageR float64 `gorm:"column:voltage_r;type:numeric"`
	VoltageY float64 `gorm:"column:voltage_y;type:numeric"`
	VoltageB float64 `gorm:"column:voltage_b;type:numeric"`

	CurrentR float64 `gorm:"column:current_r;type:numeric"`
	CurrentY float64 `gorm:"column:current_y;type:numeric"`
	CurrentB float64 `gorm:"column:current_b;type:numeric"`

	KwImport  float64 `gorm:"column:kw_import;type:numeric"`
	KwhImport float64 `gorm:"column:kwh_import;type:numeric"`

	PowerFactor float64   `gorm:"column:power_factor;type:numeric(5,2)"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (LSData) TableName() string { return "ls_data" }

