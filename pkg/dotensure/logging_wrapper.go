package dotensure

import (
	"context"
	"database/sql"

	"github.com/kayrein/dotensure/internal"
	"github.com/qustavo/dotsql"
)

type DotSqlLoggingWrapper struct {
	tag string
	*dotsql.DotSql
}

func (w *DotSqlLoggingWrapper) WithData(any any) DotSql {
	withData := w.DotSql.WithData(any)
	return &DotSqlLoggingWrapper{w.tag, &withData}
}

func (w *DotSqlLoggingWrapper) Prepare(db dotsql.Preparer, name string) (Statement, error) {
	stmt, err := db.Prepare(name)
	if err != nil {
		return nil, err
	}
	return &statementWrapper{w.tag, name, stmt}, nil
}

func (w *DotSqlLoggingWrapper) PrepareContext(ctx context.Context, db dotsql.PreparerContext, name string) (Statement, error) {
	stmt, err := db.PrepareContext(ctx, name)
	if err != nil {
		return nil, err
	}
	return &statementWrapper{w.tag, name, stmt}, nil
}

func (w *DotSqlLoggingWrapper) Query(db dotsql.Queryer, name string, args ...interface{}) (Rows, error) {
	rows, err := w.DotSql.Query(db, name, args...)
	return &rowsWrapper{w.tag, name, rows}, err
}

func (w *DotSqlLoggingWrapper) QueryContext(ctx context.Context, db dotsql.QueryerContext, name string, args ...interface{}) (Rows, error) {
	rows, err := w.DotSql.QueryContext(ctx, db, name, args...)
	return &rowsWrapper{w.tag, name, rows}, err
}

func (w *DotSqlLoggingWrapper) QueryRow(db dotsql.QueryRower, name string, args ...interface{}) (*sql.Row, error) {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: name})
	return w.DotSql.QueryRow(db, name, args...)
}
func (w *DotSqlLoggingWrapper) QueryRowContext(ctx context.Context, db dotsql.QueryRowerContext, name string, args ...interface{}) (*sql.Row, error) {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: name})
	return w.DotSql.QueryRowContext(ctx, db, name, args...)
}

func (w *DotSqlLoggingWrapper) Exec(db dotsql.Execer, name string, args ...interface{}) (sql.Result, error) {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: name})
	return w.DotSql.Exec(db, name, args...)
}

func (w *DotSqlLoggingWrapper) ExecContext(ctx context.Context, db dotsql.ExecerContext, name string, args ...interface{}) (sql.Result, error) {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: name})
	return w.DotSql.ExecContext(ctx, db, name, args...)
}

func (w *DotSqlLoggingWrapper) Raw(name string) (string, error) {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: name})
	return w.DotSql.Raw(name)
}
