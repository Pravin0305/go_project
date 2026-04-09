package dto

type ConsumptionDetailsRow struct {
	SNo          int64   `json:"sNo"`
	MeterNumber  string  `json:"meterNumber"`
	ConsumerName string  `json:"consumerName"`
	Consumption  float64 `json:"consumption"` // kWh
	Amount       float64 `json:"amount"`      // INR
	DateTime     string  `json:"dateTime"`    // RFC3339
}

type ConsumptionDetailsResponse struct {
	Data []ConsumptionDetailsRow `json:"data"`
	Pagination struct {
		CurrentPage int `json:"currentPage"`
		TotalPages  int `json:"totalPages"`
		TotalCount  int `json:"totalCount"`
		Limit       int `json:"limit"`
		HasNextPage bool `json:"hasNextPage"`
		HasPrevPage bool `json:"hasPrevPage"`
	} `json:"pagination"`
}

