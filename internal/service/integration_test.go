package service_test

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DedMoroz38/test-wallet-service/internal/domain"
	"github.com/DedMoroz38/test-wallet-service/internal/repository"
	"github.com/DedMoroz38/test-wallet-service/internal/service"
)

func TestConcurrentWithdraw_AppliedExactlyOnce(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run integration tests")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	const (
		playerID      = "a0000000-0000-0000-0000-000000000001"
		txID          = "integ-concurrent-withdraw-001"
		startBalance  = int64(10000)
		withdrawAmount = int64(1000)
	)

	_, err = pool.Exec(ctx, `UPDATE players SET balance = $1 WHERE id = $2`, startBalance, playerID)
	if err != nil {
		t.Fatalf("seed balance: %v", err)
	}
	_, err = pool.Exec(ctx, `DELETE FROM transactions WHERE transaction_id = $1`, txID)
	if err != nil {
		t.Fatalf("clean transactions: %v", err)
	}

	repo := repository.New(pool)
	svc := service.New(repo)

	const N = 100
	errs := make([]error, N)

	var wg sync.WaitGroup
	ready := make(chan struct{})

	for i := range N {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-ready
			_, errs[i] = svc.ApplyTransaction(ctx, service.ApplyRequest{
				TransactionID: txID,
				PlayerID:      playerID,
				Type:          domain.Withdraw,
				Amount:        withdrawAmount,
				Currency:      "eur",
			})
		}(i)
	}

	close(ready)
	wg.Wait()

	for i, e := range errs {
		if e != nil {
			t.Errorf("goroutine %d: unexpected error: %v", i, e)
		}
	}

	var finalBalance int64
	if err := pool.QueryRow(ctx, `SELECT balance FROM players WHERE id = $1`, playerID).Scan(&finalBalance); err != nil {
		t.Fatalf("read balance: %v", err)
	}

	want := startBalance - withdrawAmount
	if finalBalance != want {
		t.Fatalf("balance = %d, want %d — withdraw was applied %d time(s) instead of 1",
			finalBalance, want, (startBalance-finalBalance)/withdrawAmount)
	}

	var txCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM transactions WHERE transaction_id = $1`, txID).Scan(&txCount); err != nil {
		t.Fatalf("count transactions: %v", err)
	}
	if txCount != 1 {
		t.Fatalf("transaction rows = %d, want 1", txCount)
	}
}
