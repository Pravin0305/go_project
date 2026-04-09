package routes

import (
	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/handler"
)

type Handlers struct {
	Consumer      *handler.ConsumerHandler
	Recharge      *handler.RechargeHandler
	Processing    *handler.ProcessingHandler
	Transactions  *handler.TransactionHandler
	RechargeLists *handler.RechargeListHandler
	Meter         *handler.MeterHandler
	Dashboard     *handler.DashboardHandler
	Tariff        *handler.TariffHandler
	Consumption   *handler.ConsumptionDetailsHandler
}

func Register(r *gin.Engine, h Handlers) {
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	r.POST("/recharge", h.Recharge.CreateRecharge)
	r.POST("/process/:meter_id", h.Processing.ProcessMeter)

	r.GET("/balance/:consumer_id", h.Consumer.GetBalance)
	r.GET("/transactions/:consumer_id", h.Transactions.ListByConsumer)
	r.GET("/recharges/:consumer_id", h.RechargeLists.ListByConsumer)

	r.GET("/meter-status/:meter_id", h.Meter.GetMeterStatus)

	r.GET("/dashboard/recharge-usage", h.Dashboard.RechargeUsageSummary)

	r.GET("/tariffs/:location", h.Tariff.GetSlabs)
	r.POST("/tariffs/:location", h.Tariff.ReplaceSlabs)

	r.GET("/consumption-details", h.Consumption.List)
}

