package ports

import (
	"context"
)

type TxRunner interface {
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}

func Execute[T any](ctx context.Context, txr TxRunner, fn func(ctx context.Context) (T, error)) (T, error) {
	var result T
	var err error
	err = txr.Execute(ctx, func(ctx context.Context) error {
		result, err = fn(ctx)
		return err
	})

	return result, err
}
