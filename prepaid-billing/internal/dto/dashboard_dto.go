package dto

type RechargeUsageSummaryRequest struct {
	// Period: "daily" or "monthly"
	Period string `form:"period" binding:"required,oneof=daily monthly"`
	// Date: YYYY-MM-DD (optional). If omitted, uses "today" in the provided timezone.
	Date string `form:"date"`
	// Timezone name, e.g. "Asia/Kolkata" (optional).
	TZ string `form:"tz"`
}

type Metric struct {
	Value    float64 `json:"value"`
	Previous float64 `json:"previous"`
	Delta    float64 `json:"delta"`
}

type CountMetric struct {
	Value    int64 `json:"value"`
	Previous int64 `json:"previous"`
	Delta    int64 `json:"delta"`
}

type TimeRange struct {
	From string `json:"from"` // RFC3339
	To   string `json:"to"`   // RFC3339 (exclusive)
}

type RechargeUsageSummaryResponse struct {
	Period string `json:"period"`
	TZ     string `json:"tz"`
	Range  TimeRange `json:"range"`
	Prev   TimeRange `json:"previous_range"`

	TotalRechargeCollection Metric      `json:"total_recharge_collection"`
	TotalUnitsConsumedKwh   Metric      `json:"total_units_consumed_kwh"`
	TotalAmountDeducted     Metric      `json:"total_amount_deducted"`
	NoOfTransactions        CountMetric `json:"no_of_transactions"`

	RechargesProcessed      CountMetric `json:"recharges_processed"`
	ConsumedFromMeters      CountMetric `json:"consumed_from_meters"`
	DeductedFromConsumers   CountMetric `json:"deducted_from_consumers"`
	TransactionsFromConsumers CountMetric `json:"transactions_from_consumers"`
}

