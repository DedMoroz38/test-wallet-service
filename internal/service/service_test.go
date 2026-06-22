package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DedMoroz38/test-wallet-service/internal/apperr"
	"github.com/DedMoroz38/test-wallet-service/internal/domain"
	"github.com/DedMoroz38/test-wallet-service/internal/service"
)

var ctx = context.Background()

func TestIdempotency_SameWithdrawTwice(t *testing.T) {
	repo := newFakeRepo(&domain.Player{ID: "p1", Balance: 1000})
	svc := service.New(repo)
	req := service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Withdraw, Amount: 300, Currency: "eur",
	}

	bal1, err1 := svc.ApplyTransaction(ctx, req)
	bal2, err2 := svc.ApplyTransaction(ctx, req)

	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: %v / %v", err1, err2)
	}
	if bal1 != bal2 {
		t.Fatalf("replay returned different balance: first=%d second=%d", bal1, bal2)
	}
	final, _ := svc.GetBalance(ctx, "p1")
	if final != 700 {
		t.Fatalf("balance mutated twice: got %d, want 700", final)
	}
}

func TestIdempotency_CancelledIDCannotBeReused(t *testing.T) {
	repo := newFakeRepo(&domain.Player{ID: "p1", Balance: 1000})
	svc := service.New(repo)

	svc.ApplyTransaction(ctx, service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Withdraw, Amount: 100, Currency: "eur",
	})
	svc.CancelTransaction(ctx, "tx1")

	_, err := svc.ApplyTransaction(ctx, service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Deposit, Amount: 50, Currency: "eur",
	})
	assertCode(t, err, "TRANSACTION_FAILED")
}

func TestInsufficientFunds_WithdrawTooMuch(t *testing.T) {
	repo := newFakeRepo(&domain.Player{ID: "p1", Balance: 1000})
	svc := service.New(repo)

	_, err := svc.ApplyTransaction(ctx, service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Withdraw, Amount: 2000, Currency: "eur",
	})
	assertCode(t, err, "INSUFFICIENT_FUNDS")

	bal, _ := svc.GetBalance(ctx, "p1")
	if bal != 1000 {
		t.Fatalf("balance changed after failed withdraw: got %d, want 1000", bal)
	}
}

func TestInsufficientFunds_WithdrawEntireBalance(t *testing.T) {
	repo := newFakeRepo(&domain.Player{ID: "p1", Balance: 1000})
	svc := service.New(repo)

	bal, err := svc.ApplyTransaction(ctx, service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Withdraw, Amount: 1000, Currency: "eur",
	})
	if err != nil || bal != 0 {
		t.Fatalf("got (%d, %v), want (0, nil)", bal, err)
	}
}

func TestInsufficientFunds_ZeroAmount(t *testing.T) {
	repo := newFakeRepo(&domain.Player{ID: "p1", Balance: 1000})
	svc := service.New(repo)

	bal, err := svc.ApplyTransaction(ctx, service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Withdraw, Amount: 0, Currency: "eur",
	})
	if err != nil || bal != 1000 {
		t.Fatalf("got (%d, %v), want (1000, nil)", bal, err)
	}
}

func TestCancel_WithdrawRestoresBalance(t *testing.T) {
	repo := newFakeRepo(&domain.Player{ID: "p1", Balance: 1000})
	svc := service.New(repo)

	svc.ApplyTransaction(ctx, service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Withdraw, Amount: 300, Currency: "eur",
	})

	bal, err := svc.CancelTransaction(ctx, "tx1")
	if err != nil || bal != 1000 {
		t.Fatalf("got (%d, %v), want (1000, nil)", bal, err)
	}
}

func TestCancel_DoubleCancelIdempotent(t *testing.T) {
	repo := newFakeRepo(&domain.Player{ID: "p1", Balance: 1000})
	svc := service.New(repo)

	svc.ApplyTransaction(ctx, service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Withdraw, Amount: 300, Currency: "eur",
	})

	bal1, _ := svc.CancelTransaction(ctx, "tx1")
	bal2, _ := svc.CancelTransaction(ctx, "tx1")

	if bal1 != bal2 {
		t.Fatalf("double cancel returned different balances: %d vs %d", bal1, bal2)
	}
	final, _ := svc.GetBalance(ctx, "p1")
	if final != 1000 {
		t.Fatalf("balance refunded twice: got %d, want 1000", final)
	}
}

func TestCancel_DepositCannotBeCancelled(t *testing.T) {
	repo := newFakeRepo(&domain.Player{ID: "p1", Balance: 1000})
	svc := service.New(repo)

	svc.ApplyTransaction(ctx, service.ApplyRequest{
		TransactionID: "tx1", PlayerID: "p1", Type: domain.Deposit, Amount: 200, Currency: "eur",
	})

	_, err := svc.CancelTransaction(ctx, "tx1")
	assertCode(t, err, "TRANSACTION_FAILED")
}

func TestCancel_NotFoundIsIdempotent(t *testing.T) {
	svc := service.New(newFakeRepo(&domain.Player{ID: "p1", Balance: 500}))

	bal, err := svc.CancelTransaction(ctx, "nonexistent")
	if err != nil || bal != 0 {
		t.Fatalf("got (%d, %v), want (0, nil)", bal, err)
	}
}

func assertCode(t *testing.T, err error, code string) {
	t.Helper()
	var ae *apperr.AppError
	if !errors.As(err, &ae) {
		t.Fatalf("expected *apperr.AppError, got %T: %v", err, err)
	}
	if ae.Code != code {
		t.Fatalf("expected code %q, got %q", code, ae.Code)
	}
}
