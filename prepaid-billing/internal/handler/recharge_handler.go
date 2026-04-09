package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/dto"
	"prepaid-billing/internal/service"
)

type RechargeHandler struct {
	recharge *service.RechargeService
}

func NewRechargeHandler(recharge *service.RechargeService) *RechargeHandler {
	return &RechargeHandler{recharge: recharge}
}

// CreateRecharge godoc
// @Summary Recharge wallet (simulate Razorpay)
// @Tags recharge
// @Accept json
// @Produce json
// @Param body body dto.RechargeRequest true "Recharge request"
// @Success 200 {object} dto.RechargeResponse
// @Failure 400 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /recharge [post]
func (h *RechargeHandler) CreateRecharge(c *gin.Context) {
	var req dto.RechargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	res, err := h.recharge.RechargeSimulate(c.Request.Context(), req.ConsumerID, req.Amount)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.RechargeResponse{
		ConsumerID:      res.ConsumerID,
		Amount:          res.Amount,
		NewBalance:      res.NewBalance,
		RazorpayOrderID: res.RazorpayOrderID,
		RechargeID:      res.RechargeID,
		TransactionID:   res.TransactionID,
	})
}

