package dotensure

import (
	"context"
	"database/sql"
)

type invisibleStatementWrapper struct {
	statement *sql.Stmt
}

func (w *invisibleStatementWrapper) Exec(args ...any) (sql.Result, error) {
	return w.statement.Exec(args)
}

func (w *invisibleStatementWrapper) ExecContext(ctx context.Context, args ...any) (sql.Result, error) {
	return w.statement.ExecContext(ctx, args)
}

func (w *invisibleStatementWrapper) Query(args ...any) (Rows, error) {
	return w.statement.Query(args)
}

func (w *invisibleStatementWrapper) QueryContext(ctx context.Context, args ...any) (Rows, error) {
	return w.statement.QueryContext(ctx, args)
}

func (w *invisibleStatementWrapper) QueryRow(args ...any) *sql.Row {
	return w.statement.QueryRow(args...)
}

func (w *invisibleStatementWrapper) QueryRowContext(ctx context.Context, args ...any) *sql.Row {
	return w.statement.QueryRowContext(ctx, args...)
}

func (w *invisibleStatementWrapper) Close() error {
	return w.statement.Close()
}
