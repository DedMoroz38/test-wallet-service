package service

import (
	"context"
	"errors"
	"time"

	"github.com/DedMoroz38/test-wallet-service/internal/apperr"
	"github.com/DedMoroz38/test-wallet-service/internal/domain"
)

type Service struct {
	repo   Repository
	events EventSink 
}

func New(repo Repository, events ...EventSink) *Service {
	s := &Service{repo: repo}
	if len(events) > 0 {
		s.events = events[0]
	}
	return s
}

type ApplyRequest struct {
	TransactionID string
	PlayerID      string
	Type          domain.TxType
	Amount        int64
	Currency      string
}

func (s *Service) GetBalance(ctx context.Context, playerID string) (int64, error) {
	player, err := s.repo.GetPlayer(ctx, playerID)
	if err != nil {
		if errors.Is(err, domain.ErrPlayerNotFound) {
			return 0, apperr.ValidationError("player not found")
		}
		return 0, apperr.TransactionFailed("internal error")
	}
	return player.Balance, nil
}

func (s *Service) ApplyTransaction(ctx context.Context, req ApplyRequest) (int64, error) {
	var newBalance int64
	var applied bool 

	err := s.repo.WithinTx(ctx, func(tx TxRepo) error {
		player, err := tx.LockPlayer(ctx, req.PlayerID)
		if err != nil {
			if errors.Is(err, domain.ErrPlayerNotFound) {
				return apperr.ValidationError("player not found")
			}
			return apperr.TransactionFailed("internal error")
		}

		existing, err := tx.GetTransaction(ctx, req.TransactionID)
		if err != nil && !errors.Is(err, domain.ErrTransactionNotFound) {
			return apperr.TransactionFailed("internal error")
		}
		if existing != nil {
			if existing.Status == domain.StatusCancelled {
				return apperr.TransactionFailed("transaction ID was previously cancelled")
			}
			newBalance = existing.BalanceAfter
			return nil
		}

		switch req.Type {
		case domain.Withdraw:
			if player.Balance < req.Amount {
				return apperr.InsufficientFunds("insufficient funds")
			}
			newBalance = player.Balance - req.Amount
		case domain.Deposit:
			newBalance = player.Balance + req.Amount
		default:
			return apperr.ValidationError("unknown transaction type")
		}

		record := &domain.Transaction{
			ID:            req.TransactionID,
			PlayerID:      req.PlayerID,
			Type:          req.Type,
			Status:        domain.StatusApplied,
			Amount:        req.Amount,
			Currency:      req.Currency,
			BalanceBefore: player.Balance,
			BalanceAfter:  newBalance,
			CreatedAt:     time.Now(),
		}
		if err := tx.InsertTransaction(ctx, record); err != nil {
			return apperr.TransactionFailed("internal error")
		}
		if err := tx.UpdateBalance(ctx, req.PlayerID, newBalance); err != nil {
			return apperr.TransactionFailed("internal error")
		}
		applied = true
		return nil
	})
	if err != nil {
		return 0, err
	}
	if applied && s.events != nil {
		s.events.Publish(domain.TransactionEvent{
			TransactionID: req.TransactionID,
			PlayerID:      req.PlayerID,
			Type:          req.Type,
			Amount:        req.Amount,
			Currency:      req.Currency,
			NewBalance:    newBalance,
		})
	}
	return newBalance, nil
}

func (s *Service) CancelTransaction(ctx context.Context, txID string) (int64, error) {
	var balance int64
	err := s.repo.WithinTx(ctx, func(tx TxRepo) error {
		existing, err := tx.GetTransaction(ctx, txID)
		if err != nil {
			if errors.Is(err, domain.ErrTransactionNotFound) {
				return nil 
			}
			return apperr.TransactionFailed("internal error")
		}
		if existing.Type == domain.Deposit {
			return apperr.TransactionFailed("cannot cancel a deposit")
		}

		player, err := tx.LockPlayer(ctx, existing.PlayerID)
		if err != nil {
			return apperr.TransactionFailed("internal error")
		}

		existing, err = tx.GetTransaction(ctx, txID)
		if err != nil {
			return apperr.TransactionFailed("internal error")
		}
		if existing.Status == domain.StatusCancelled {
			balance = player.Balance
			return nil
		}

		balance = player.Balance + existing.Amount
		if err := tx.UpdateTransactionStatus(ctx, txID, domain.StatusCancelled); err != nil {
			return apperr.TransactionFailed("internal error")
		}
		if err := tx.UpdateBalance(ctx, existing.PlayerID, balance); err != nil {
			return apperr.TransactionFailed("internal error")
		}
		return nil
	})
	return balance, err
}
