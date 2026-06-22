package domain

import "errors"

var (
    ErrInsufficientFunds    = errors.New("INSUFFICIENT_FUNDS")
    ErrTransactionNotFound  = errors.New("TRANSACTION_NOT_FOUND")
    ErrDuplicateTx          = errors.New("DUPLICATE_TRANSACTION")
    ErrCancelDepositDenied  = errors.New("CANCEL_DEPOSIT_DENIED")
    ErrTransactionCancelled = errors.New("TRANSACTION_CANCELLED")
    ErrPlayerNotFound       = errors.New("PLAYER_NOT_FOUND")
    ErrValidation           = errors.New("VALIDATION_ERROR")
    ErrUnauthorized         = errors.New("UNAUTHORIZED")
)