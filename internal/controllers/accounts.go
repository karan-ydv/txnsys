package controllers

import (
	"errors"
	"net/http"
	"txnsys/internal/dto"
	"txnsys/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AccountsController struct {
	AccountsService *service.AccountsService
}

func (ac *AccountsController) CreateAccount(ctx *gin.Context) {
	var req dto.CreateAccountRequest
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	account, err := ac.AccountsService.CreateAccount(ctx.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Account already exists"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, dto.GetAccountResponse{
		AccountId: account.ID,
		Balance:   account.Balance,
	})
}

func (ac *AccountsController) GetAccount(ctx *gin.Context) {
	var req dto.GetAccountRequest
	err := ctx.ShouldBindUri(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account, err := ac.AccountsService.GetAccount(ctx.Request.Context(), req.AccountId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, dto.GetAccountResponse{
		AccountId: account.ID,
		Balance:   account.Balance,
	})
}
