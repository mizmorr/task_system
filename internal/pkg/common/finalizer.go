package common

import "context"

type Finalizer interface {
	Rollback() (bool, error)
	Commit(ctx context.Context) (bool, error)
}
