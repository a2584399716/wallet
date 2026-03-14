package service

import (
	"context"
	"errors"
	"time"

	"wallet/model"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func CreateWallet(ctx context.Context) *model.Wallet {
	var (
		now      = time.Now()
		walletID = uuid.New()
	)
	newWallet := &model.Wallet{
		ID:        walletID,
		CreatedAt: now.Unix(),
		UpdatedAt: now.Unix(),
		Balance:   decimal.Decimal{},
	}
	model.WalletRepo.Wallets.Store(walletID.String(), newWallet)
	return newWallet
}

func GetWallet(ctx context.Context, walletID string) (*model.Wallet, error) {
	value, ok := model.WalletRepo.Wallets.Load(walletID)
	if !ok {
		return nil, errors.New("wallet not found")
	}
	wallet := value.(*model.Wallet)
	wallet.Lock.RLock()
	defer wallet.Lock.RUnlock()
	return wallet, nil
}

func AddChips(ctx context.Context, walletID string, amount decimal.Decimal) (*model.Wallet, error) {
	value, ok := model.WalletRepo.Wallets.Load(walletID)
	if !ok {
		return nil, errors.New("wallet not found")
	}
	wallet := value.(*model.Wallet)
	wallet.Lock.Lock()
	defer wallet.Lock.Unlock()
	wallet.Balance = wallet.Balance.Add(amount)
	return wallet, nil
}

func Transfer(ctx context.Context, fromWalletID, toWalletID string, amount decimal.Decimal) error {
	from, ok := model.WalletRepo.Wallets.Load(fromWalletID)
	if !ok {
		return errors.New("from wallet not found")
	}
	to, ok := model.WalletRepo.Wallets.Load(toWalletID)
	if !ok {
		return errors.New("to wallet not found")
	}
	fromWallet := from.(*model.Wallet)
	toWallet := to.(*model.Wallet)
	// 两个钱包排序 先锁id小的钱包
	var minIDWallet, maxIDWallet *model.Wallet
	if fromWallet.ID.String() < toWallet.ID.String() {
		minIDWallet, maxIDWallet = fromWallet, toWallet
	} else {
		minIDWallet, maxIDWallet = toWallet, fromWallet
	}
	minIDWallet.Lock.Lock()
	defer minIDWallet.Lock.Unlock()
	maxIDWallet.Lock.Lock()
	defer maxIDWallet.Lock.Unlock()
	// 检查from钱包余额是否够减去余额大于0
	if fromWallet.Balance.LessThan(amount) {
		return errors.New("not enough balance")
	}
	fromWallet.Balance = fromWallet.Balance.Sub(amount)
	toWallet.Balance = toWallet.Balance.Add(amount)
	return nil
}
