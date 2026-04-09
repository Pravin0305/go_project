package dto

type BalanceResponse struct {
	ConsumerID uint64  `json:"consumer_id"`
	Balance    float64 `json:"balance"`
}

