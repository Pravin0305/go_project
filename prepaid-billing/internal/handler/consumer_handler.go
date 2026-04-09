package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/dto"
	"prepaid-billing/internal/service"
)

type ConsumerHandler struct {
	consumers *service.ConsumerService
}

func NewConsumerHandler(consumers *service.ConsumerService) *ConsumerHandler {
	return &ConsumerHandler{consumers: consumers}
}

// GetBalance godoc
// @Summary Get wallet balance
// @Tags consumer
// @Produce json
// @Param consumer_id path int true "Consumer ID"
// @Success 200 {object} dto.BalanceResponse
// @Failure 400 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /balance/{consumer_id} [get]
func (h *ConsumerHandler) GetBalance(c *gin.Context) {
	idStr := c.Param("consumer_id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid consumer_id"})
		return
	}

	bal, err := h.consumers.GetBalance(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.BalanceResponse{
		ConsumerID: id,
		Balance:    bal,
	})
}

