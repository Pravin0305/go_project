package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/service"
)

type RechargeListHandler struct {
	recharges *service.RechargeListService
}

func NewRechargeListHandler(recharges *service.RechargeListService) *RechargeListHandler {
	return &RechargeListHandler{recharges: recharges}
}

// ListByConsumer godoc
// @Summary List recharges for a consumer
// @Tags recharge
// @Produce json
// @Param consumer_id path int true "Consumer ID"
// @Param limit query int false "Limit (max 2000)"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /recharges/{consumer_id} [get]
func (h *RechargeListHandler) ListByConsumer(c *gin.Context) {
	idStr := c.Param("consumer_id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid consumer_id"})
		return
	}

	limit := 200
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 2000 {
			limit = v
		}
	}

	rows, err := h.recharges.ListByConsumerID(c.Request.Context(), id, limit)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"consumer_id": id, "recharges": rows})
}

