package model

import (
	"sync"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type InMemoryWalletRepo struct {
	Wallets sync.Map
}

var WalletRepo = &InMemoryWalletRepo{
	Wallets: sync.Map{},
}

type Wallet struct {
	ID        uuid.UUID       `json:"id"`
	CreatedAt int64           `json:"created_at"`
	UpdatedAt int64           `json:"updated_at"`
	Balance   decimal.Decimal `json:"balance,float64"`
	Lock      sync.RWMutex    `json:"-"`
}
