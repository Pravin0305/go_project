package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/service"
)

type ConsumptionDetailsHandler struct {
	svc *service.ConsumptionDetailsService
}

func NewConsumptionDetailsHandler(svc *service.ConsumptionDetailsService) *ConsumptionDetailsHandler {
	return &ConsumptionDetailsHandler{svc: svc}
}

// List godoc
// @Summary List consumption details (derived from debit transactions)
// @Tags consumption
// @Produce json
// @Param page query int false "Page (default 1)"
// @Param limit query int false "Limit (default 10, max 200)"
// @Success 200 {object} dto.ConsumptionDetailsResponse
// @Failure 400 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /consumption-details [get]
func (h *ConsumptionDetailsHandler) List(c *gin.Context) {
	page := 1
	limit := 10
	if v := c.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}

	out, err := h.svc.List(c.Request.Context(), page, limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

