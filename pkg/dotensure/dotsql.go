package dotensure

import (
	"context"
	"database/sql"

	"github.com/qustavo/dotsql"
)

type DotSql interface {
	WithData(data any) DotSql
	Prepare(db dotsql.Preparer, name string) (Statement, error)
	PrepareContext(ctx context.Context, db dotsql.PreparerContext, name string) (Statement, error)
	Query(db dotsql.Queryer, name string, args ...interface{}) (Rows, error)
	QueryContext(ctx context.Context, db dotsql.QueryerContext, name string, args ...interface{}) (Rows, error)
	QueryRow(db dotsql.QueryRower, name string, args ...interface{}) (*sql.Row, error)
	QueryRowContext(ctx context.Context, db dotsql.QueryRowerContext, name string, args ...interface{}) (*sql.Row, error)
	Exec(db dotsql.Execer, name string, args ...interface{}) (sql.Result, error)
	ExecContext(ctx context.Context, db dotsql.ExecerContext, name string, args ...interface{}) (sql.Result, error)
	Raw(name string) (string, error)
}

type Rows interface {
	Next() bool
	NextResultSet() bool
	Err() error
	Scan(dest ...any) error
	Close() error
}

type Statement interface {
	Exec(args ...any) (sql.Result, error)
	ExecContext(ctx context.Context, args ...any) (sql.Result, error)
	Query(args ...any) (Rows, error)
	QueryContext(ctx context.Context, args ...any) (Rows, error)
	QueryRow(args ...any) *sql.Row
	QueryRowContext(ctx context.Context, args ...any) *sql.Row
	Close() error
}
