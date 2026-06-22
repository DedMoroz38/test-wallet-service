package service

import (
	"context"

	"github.com/DedMoroz38/test-wallet-service/internal/domain"
)

type Repository interface {
	GetPlayer(ctx context.Context, id string) (*domain.Player, error)
	WithinTx(ctx context.Context, fn func(TxRepo) error) error
}

type EventSink interface {
	Publish(domain.TransactionEvent)
}

type TxRepo interface {
	LockPlayer(ctx context.Context, id string) (*domain.Player, error)
	UpdateBalance(ctx context.Context, id string, balance int64) error
	GetTransaction(ctx context.Context, id string) (*domain.Transaction, error)
	InsertTransaction(ctx context.Context, tx *domain.Transaction) error
	UpdateTransactionStatus(ctx context.Context, id string, status domain.TxStatus) error
}
