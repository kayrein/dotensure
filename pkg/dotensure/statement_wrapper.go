package dotensure

import (
	"context"
	"database/sql"

	"github.com/kayrein/dotensure/internal"
)

type statementWrapper struct {
	tag       string
	queryName string
	statement *sql.Stmt
}

func (w *statementWrapper) Exec(args ...any) (sql.Result, error) {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: w.queryName})
	return w.statement.Exec(args)
}

func (w *statementWrapper) ExecContext(ctx context.Context, args ...any) (sql.Result, error) {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: w.queryName})
	return w.statement.ExecContext(ctx, args)
}

func (w *statementWrapper) Query(args ...any) (Rows, error) {
	rows, err := w.statement.Query(args)
	if err != nil {
		return nil, err
	}
	return &rowsWrapper{w.tag, w.queryName, rows}, nil
}

func (w *statementWrapper) QueryContext(ctx context.Context, args ...any) (Rows, error) {
	rows, err := w.statement.QueryContext(ctx, args...)
	if err != nil {
		return nil, err
	}
	return &rowsWrapper{w.tag, w.queryName, rows}, nil
}

func (w *statementWrapper) QueryRow(args ...any) *sql.Row {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: w.queryName})
	return w.statement.QueryRow(args...)
}

func (w *statementWrapper) QueryRowContext(ctx context.Context, args ...any) *sql.Row {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: w.queryName})
	return w.statement.QueryRowContext(ctx, args...)
}

func (w *statementWrapper) Close() error {
	return w.statement.Close()
}
