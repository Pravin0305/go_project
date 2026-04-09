package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/dto"
	"prepaid-billing/internal/service"
)

type ProcessingHandler struct {
	proc *service.ProcessingService
}

func NewProcessingHandler(proc *service.ProcessingService) *ProcessingHandler {
	return &ProcessingHandler{proc: proc}
}

// ProcessMeter godoc
// @Summary Process consumption for a meter (15-min intervals)
// @Tags processing
// @Accept json
// @Produce json
// @Param meter_id path string true "Meter ID (must be numeric string matching ls_data.meter_id)"
// @Param body body dto.ProcessRequest false "Optional processing options"
// @Success 200 {object} dto.ProcessResponse
// @Failure 400 {object} map[string]any
// @Failure 404 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /process/{meter_id} [post]
func (h *ProcessingHandler) ProcessMeter(c *gin.Context) {
	meterID := strings.TrimSpace(c.Param("meter_id"))
	if meterID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "meter_id is required"})
		return
	}

	var req dto.ProcessRequest
	_ = c.ShouldBindJSON(&req) // body optional

	var from *time.Time
	if req.FromInclusive != nil && *req.FromInclusive != "" {
		t, err := time.Parse(time.RFC3339, *req.FromInclusive)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "from_inclusive must be RFC3339"})
			return
		}
		tt := t.UTC()
		from = &tt
	}

	res, err := h.proc.ProcessConsumption(c.Request.Context(), meterID, from, req.Limit)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.ProcessResponse{
		MeterID:          res.MeterID,
		ConsumerID:       res.ConsumerID,
		Location:         res.Location,
		ProcessedRecords: res.ProcessedRecords,
		TotalUnits:       res.TotalUnits,
		TotalAmount:      res.TotalAmount,
		StartingBalance:  res.StartingBalance,
		EndingBalance:    res.EndingBalance,
		StoppedReason:    res.StoppedReason,
	})
}

