package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/dto"
	"prepaid-billing/internal/service"
)

type DashboardHandler struct {
	svc *service.DashboardService
}

func NewDashboardHandler(svc *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

// RechargeUsageSummary godoc
// @Summary Recharge & Usage dashboard summary
// @Tags dashboard
// @Produce json
// @Param period query string true "daily|monthly"
// @Param date query string false "YYYY-MM-DD (optional)"
// @Param tz query string false "IANA tz name (default Asia/Kolkata)"
// @Success 200 {object} dto.RechargeUsageSummaryResponse
// @Failure 400 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /dashboard/recharge-usage [get]
func (h *DashboardHandler) RechargeUsageSummary(c *gin.Context) {
	var q dto.RechargeUsageSummaryRequest
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query"})
		return
	}

	out, err := h.svc.RechargeUsageSummary(c.Request.Context(), q.Period, q.Date, q.TZ)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, out)
}

