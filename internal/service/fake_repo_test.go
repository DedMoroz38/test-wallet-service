package service_test

import (
	"context"
	"fmt"

	"github.com/DedMoroz38/test-wallet-service/internal/domain"
	"github.com/DedMoroz38/test-wallet-service/internal/service"
)

type fakeRepo struct {
	players      map[string]*domain.Player
	transactions map[string]*domain.Transaction
}

func newFakeRepo(players ...*domain.Player) *fakeRepo {
	r := &fakeRepo{
		players:      make(map[string]*domain.Player),
		transactions: make(map[string]*domain.Transaction),
	}
	for _, p := range players {
		cp := *p
		r.players[p.ID] = &cp
	}
	return r
}

func (r *fakeRepo) GetPlayer(ctx context.Context, id string) (*domain.Player, error) {
	p, ok := r.players[id]
	if !ok {
		return nil, domain.ErrPlayerNotFound
	}
	cp := *p
	return &cp, nil
}

func (r *fakeRepo) WithinTx(ctx context.Context, fn func(service.TxRepo) error) error {
	return fn(r)
}

func (r *fakeRepo) LockPlayer(ctx context.Context, id string) (*domain.Player, error) {
	return r.GetPlayer(ctx, id)
}

func (r *fakeRepo) UpdateBalance(ctx context.Context, id string, balance int64) error {
	p, ok := r.players[id]
	if !ok {
		return domain.ErrPlayerNotFound
	}
	p.Balance = balance
	return nil
}

func (r *fakeRepo) GetTransaction(ctx context.Context, id string) (*domain.Transaction, error) {
	tx, ok := r.transactions[id]
	if !ok {
		return nil, domain.ErrTransactionNotFound
	}
	cp := *tx
	return &cp, nil
}

func (r *fakeRepo) InsertTransaction(ctx context.Context, tx *domain.Transaction) error {
	if _, exists := r.transactions[tx.ID]; exists {
		panic(fmt.Sprintf("fake: InsertTransaction called with duplicate ID %q", tx.ID))
	}
	cp := *tx
	r.transactions[tx.ID] = &cp
	return nil
}

func (r *fakeRepo) UpdateTransactionStatus(ctx context.Context, id string, status domain.TxStatus) error {
	tx, ok := r.transactions[id]
	if !ok {
		return domain.ErrTransactionNotFound
	}
	tx.Status = status
	return nil
}
