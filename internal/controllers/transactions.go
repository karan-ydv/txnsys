package controllers

import (
	"errors"
	"net/http"
	"txnsys/internal/dto"
	"txnsys/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type TransactionsController struct {
	TransactionsService *service.TransactionsService
}

func (tc *TransactionsController) CreateTransaction(ctx *gin.Context) {
	var req dto.TransactionRequest
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Amount.LessThanOrEqual(decimal.Zero) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be greater than 0"})
		return
	}

	err = tc.TransactionsService.CreateTransaction(ctx.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrForeignKeyViolated):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Source or destination account not found"})
		case errors.Is(err, gorm.ErrCheckConstraintViolated):
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient balance"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"message": "Transaction created successfully"})
}
