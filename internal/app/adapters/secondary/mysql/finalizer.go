package mysql

import (
	"context"
	"database/sql"
	"sync/atomic"
)

type transactionFinalizer struct {
	tx        *sql.Tx
	completed atomic.Bool
}

func newFinalizer(tx *sql.Tx) *transactionFinalizer {
	return &transactionFinalizer{tx: tx, completed: atomic.Bool{}}
}

func (t *transactionFinalizer) Commit(ctx context.Context) (bool, error) {
	if !t.completed.CompareAndSwap(false, true) {
		return false, nil
	}

	type result struct {
		err error
	}
	done := make(chan result, 1)
	go func() {
		done <- result{err: t.tx.Commit()}
	}()

	select {
	case <-ctx.Done():
		<-done
		return false, ctx.Err()
	case res := <-done:
		if res.err != nil {
			return false, res.err
		}
		return true, nil
	}
}

func (t *transactionFinalizer) Rollback() (bool, error) {
	if t.completed.CompareAndSwap(false, true) {
		if err := t.tx.Rollback(); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}
