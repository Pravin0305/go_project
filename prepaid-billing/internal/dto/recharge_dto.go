package dto

type RechargeRequest struct {
	ConsumerID uint64  `json:"consumer_id" binding:"required,min=1"`
	Amount     float64 `json:"amount" binding:"required,gt=0"`
}

type RechargeResponse struct {
	ConsumerID      uint64  `json:"consumer_id"`
	Amount          float64 `json:"amount"`
	NewBalance      float64 `json:"new_balance"`
	RazorpayOrderID string  `json:"razorpay_order_id"`
	RechargeID      uint64  `json:"recharge_id"`
	TransactionID   uint64  `json:"transaction_id"`
}

