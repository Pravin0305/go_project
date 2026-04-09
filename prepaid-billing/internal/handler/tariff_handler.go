package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/dto"
	"prepaid-billing/internal/service"
)

type TariffHandler struct {
	svc *service.TariffService
}

func NewTariffHandler(svc *service.TariffService) *TariffHandler {
	return &TariffHandler{svc: svc}
}

// GetSlabs godoc
// @Summary Get tariff slabs by location
// @Tags tariff
// @Produce json
// @Param location path string true "Location / project name (e.g., NTPL, Secunderabad)"
// @Success 200 {object} dto.TariffResponse
// @Failure 400 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /tariffs/{location} [get]
func (h *TariffHandler) GetSlabs(c *gin.Context) {
	location := c.Param("location")
	out, err := h.svc.GetSlabs(c.Request.Context(), location)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}

// ReplaceSlabs godoc
// @Summary Replace tariff slabs for a location
// @Tags tariff
// @Accept json
// @Produce json
// @Param location path string true "Location / project name (e.g., NTPL, Secunderabad)"
// @Param body body dto.UpsertTariffRequest true "Tariff slabs"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /tariffs/{location} [post]
func (h *TariffHandler) ReplaceSlabs(c *gin.Context) {
	location := c.Param("location")
	var body dto.UpsertTariffRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if body.Location != "" && body.Location != location {
		c.JSON(http.StatusBadRequest, gin.H{"error": "location mismatch"})
		return
	}
	if err := h.svc.ReplaceSlabs(c.Request.Context(), location, body.Slabs); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

