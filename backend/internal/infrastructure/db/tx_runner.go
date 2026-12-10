package db

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
)

type txKey struct{}

type TxRunner struct {
	pool *pgxpool.Pool
}

var _ ports.TxRunner = (*TxRunner)(nil)

func NewTxRunner(pool *pgxpool.Pool) *TxRunner {
	return &TxRunner{pool: pool}
}

func (txr *TxRunner) Execute(ctx context.Context, fn func(ctx context.Context) error) error {

	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	tx, err := txr.pool.Begin(ctx)
	if err != nil {
		return err //change if needed
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			log.Panic("rollback failed", "err", err)
		}
	}()

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err //change if needed
	}

	return tx.Commit(ctx)

}
