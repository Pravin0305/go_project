package dto

type ProcessRequest struct {
	FromInclusive *string `json:"from_inclusive"` // RFC3339, optional
	Limit         int     `json:"limit" binding:"omitempty,min=1,max=5000"`
}

type ProcessResponse struct {
	MeterID          string  `json:"meter_id"`
	ConsumerID       uint64  `json:"consumer_id"`
	Location         string  `json:"location"`
	ProcessedRecords int     `json:"processed_records"`
	TotalUnits       float64 `json:"total_units"`
	TotalAmount      float64 `json:"total_amount"`
	StartingBalance  float64 `json:"starting_balance"`
	EndingBalance    float64 `json:"ending_balance"`
	StoppedReason    string  `json:"stopped_reason"`
}

