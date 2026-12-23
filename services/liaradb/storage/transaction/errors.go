package transaction

import (
	"errors"
	"fmt"

	"github.com/liaradb/liaradb/storage/transaction/record"
)

var (
	ErrTransactionFailed = errors.New("transaction failed")
	ErrUnableToRevert    = errors.New("unable to revert")
)

func errTransactionFailed(txnum record.TransactionID, err error) error {
	return fmt.Errorf("transaction %v: %w: %w", txnum, ErrTransactionFailed, err)
}
