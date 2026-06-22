package domain

import "time"

type TxType string
type TxStatus string

const (
	Withdraw TxType = "withdraw"
	Deposit  TxType = "deposit"

	StatusApplied    TxStatus = "applied"
	StatusCancelled  TxStatus = "cancelled"
)

type Player struct {
	ID       string
	Currency string
	Balance  int64
}

type Transaction struct {
	ID            string
	PlayerID      string
	Type          TxType
	Status        TxStatus
	Amount        int64
	Currency      string
	BalanceBefore int64
	BalanceAfter  int64
	CreatedAt     time.Time
}

type TransactionEvent struct {
	TransactionID string
	PlayerID      string
	Type          TxType
	Amount        int64
	Currency      string
	NewBalance    int64
}
