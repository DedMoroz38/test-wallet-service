package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DedMoroz38/test-wallet-service/internal/domain"
	"github.com/DedMoroz38/test-wallet-service/internal/service"
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) GetPlayer(ctx context.Context, id string) (*domain.Player, error) {
	var p domain.Player
	err := r.pool.QueryRow(ctx,
		`SELECT id, currency, balance FROM players WHERE id = $1`, id,
	).Scan(&p.ID, &p.Currency, &p.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPlayerNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repo) WithinTx(ctx context.Context, fn func(service.TxRepo) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) 

	if err := fn(&txRepo{tx: tx}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type txRepo struct {
	tx pgx.Tx
}

func (r *txRepo) LockPlayer(ctx context.Context, id string) (*domain.Player, error) {
	var p domain.Player
	err := r.tx.QueryRow(ctx,
		`SELECT id, currency, balance FROM players WHERE id = $1 FOR UPDATE`, id,
	).Scan(&p.ID, &p.Currency, &p.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPlayerNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *txRepo) UpdateBalance(ctx context.Context, id string, balance int64) error {
	_, err := r.tx.Exec(ctx,
		`UPDATE players SET balance = $1 WHERE id = $2`, balance, id,
	)
	return err
}

func (r *txRepo) GetTransaction(ctx context.Context, id string) (*domain.Transaction, error) {
	var t domain.Transaction
	var txType, txStatus string
	err := r.tx.QueryRow(ctx,
		`SELECT transaction_id, player_id, type, status, amount, currency,
		        balance_before, balance_after, created_at
		 FROM transactions WHERE transaction_id = $1`, id,
	).Scan(
		&t.ID, &t.PlayerID, &txType, &txStatus,
		&t.Amount, &t.Currency,
		&t.BalanceBefore, &t.BalanceAfter,
		&t.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrTransactionNotFound
	}
	if err != nil {
		return nil, err
	}
	t.Type = domain.TxType(txType)
	t.Status = domain.TxStatus(txStatus)
	return &t, nil
}

func (r *txRepo) InsertTransaction(ctx context.Context, t *domain.Transaction) error {
	_, err := r.tx.Exec(ctx,
		`INSERT INTO transactions
		   (transaction_id, player_id, type, status, amount, currency,
		    balance_before, balance_after, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		t.ID, t.PlayerID, string(t.Type), string(t.Status),
		t.Amount, t.Currency,
		t.BalanceBefore, t.BalanceAfter,
		t.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrDuplicateTx
		}
		return err
	}
	return nil
}

func (r *txRepo) UpdateTransactionStatus(ctx context.Context, id string, status domain.TxStatus) error {
	_, err := r.tx.Exec(ctx,
		`UPDATE transactions SET status = $1 WHERE transaction_id = $2`,
		string(status), id,
	)
	return err
}
