package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"prepaid-billing/internal/repository"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	switch err {
	case repository.ErrNotFound:
		c.JSON(http.StatusNotFound, errorResponse{Error: "not found"})
	case repository.ErrInvalidInput:
		c.JSON(http.StatusBadRequest, errorResponse{Error: "invalid input"})
	case repository.ErrInsufficientFunds:
		c.JSON(http.StatusPaymentRequired, errorResponse{Error: "insufficient balance"})
	default:
		c.JSON(http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}

