package controller

import (
	"wallet/service"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type walletController struct{}

var WalletController walletController

func (w *walletController) CreateWallet(ctx *gin.Context) {
	ctx.JSON(200, service.CreateWallet(ctx))
}

func (w *walletController) GetWallet(ctx *gin.Context) {
	walletID := ctx.Param("wallet_id")
	if walletID == "" {
		ctx.JSON(400, gin.H{"error": "walletID is required"})
		return
	}
	wallet, err := service.GetWallet(ctx, walletID)
	if err != nil {
		ctx.JSON(404, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, wallet)
}

func (w *walletController) AddChips(ctx *gin.Context) {
	walletID := ctx.Param("wallet_id")
	if walletID == "" {
		ctx.JSON(400, gin.H{"error": "walletID is required"})
		return
	}
	var param = struct {
		Amount decimal.Decimal `json:"amount"`
	}{}
	if err := ctx.ShouldBindJSON(&param); err != nil {
		ctx.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	wallet, err := service.AddChips(ctx, walletID, param.Amount)
	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, wallet)
}

func (w *walletController) Transfer(ctx *gin.Context) {
	var param = struct {
		Amount       decimal.Decimal `json:"amount"`
		ToWalletID   string          `json:"to_wallet_id" binding:"required"`
		FromWalletID string          `json:"from_wallet_id" binding:"required"`
	}{}
	if err := ctx.ShouldBindJSON(&param); err != nil {
		ctx.JSON(400, gin.H{"error": "invalid request"})
		return
	}
	if param.Amount.InexactFloat64() <= 0 {
		ctx.JSON(400, gin.H{"error": "amount must be greater than zero"})
		return
	}
	if param.ToWalletID == param.FromWalletID {
		ctx.JSON(400, gin.H{"error": "to wallet and from wallet cannot be the same"})
		return
	}
	err := service.Transfer(ctx, param.FromWalletID, param.ToWalletID, param.Amount)
	if err != nil {
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{"message": "transfer successful"})
}
