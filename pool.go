package pgcool

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
	"sync"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Pool struct {
	*pgxpool.Pool
}

func (p *Pool) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return p.Pool.Query(ctx, sql, args...)
}

func (p *Pool) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return p.Pool.QueryRow(ctx, sql, args...)
}

func (p *Pool) Exec(ctx context.Context, sql string, args ...any) (commandTag pgconn.CommandTag, err error) {
	return p.Pool.Exec(ctx, sql, args...)
}

func (p *Pool) Begin(ctx context.Context) (Tx, error) {
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "create transaction")
	}

	return &Transaction{
		Tx: tx,
		mu: &sync.Mutex{},
	}, nil
}

// RunTx exec sql with transaction
func (p *Pool) RunTx(ctx context.Context, fn func(tx Tx) error) error {
	var err error
	tx, err := p.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		p := recover()
		switch {
		case p != nil:
			// a panic occurred, rollback and repanic
			_ = tx.Rollback()
			panic(p)
		case err != nil:
			// something went wrong, rollback
			_ = tx.Rollback()
		default:
			// all good, commit
			err = tx.Commit()
		}
	}()

	err = fn(tx)

	return err
}

func (p *Pool) Statistics() *pgxpool.Stat {
	return p.Stat()
}

// Close ...
func (p *Pool) Close() {
	p.Pool.Close()
}
