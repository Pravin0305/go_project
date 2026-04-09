package dto

import "time"

type MeterStatusResponse struct {
	MeterID            string     `json:"meter_id"`
	ConsumerID         uint64     `json:"consumer_id"`
	ConnectionStatus   string     `json:"connection_status"`
	DisconnectedReason *string    `json:"disconnected_reason,omitempty"`
	DisconnectedAt     *time.Time `json:"disconnected_at,omitempty"`
}

