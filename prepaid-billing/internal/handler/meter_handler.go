package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/dto"
	"prepaid-billing/internal/repository"
)

type MeterHandler struct {
	meters repository.MeterRepository
}

func NewMeterHandler(meters repository.MeterRepository) *MeterHandler {
	return &MeterHandler{meters: meters}
}

// GetMeterStatus godoc
// @Summary Get meter connection status
// @Tags meter
// @Produce json
// @Param meter_id path string true "Meter ID (e.g. MTR-10001)"
// @Success 200 {object} dto.MeterStatusResponse
// @Failure 400 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /meter-status/{meter_id} [get]
func (h *MeterHandler) GetMeterStatus(c *gin.Context) {
	meterID := strings.TrimSpace(c.Param("meter_id"))
	if meterID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "meter_id is required"})
		return
	}

	m, err := h.meters.GetByMeterID(c.Request.Context(), meterID)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.MeterStatusResponse{
		MeterID:            m.MeterID,
		ConsumerID:         m.ConsumerID,
		ConnectionStatus:   m.ConnectionStatus,
		DisconnectedReason: m.DisconnectedReason,
		DisconnectedAt:     m.DisconnectedAt,
	})
}

