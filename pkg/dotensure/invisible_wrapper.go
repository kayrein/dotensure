package dotensure

import (
	"context"

	"github.com/qustavo/dotsql"
)

type invisibleWrapper struct {
	*dotsql.DotSql
}

func (w *invisibleWrapper) Query(db dotsql.Queryer, name string, args ...interface{}) (Rows, error) {
	return w.DotSql.Query(db, name, args...)
}

func (w *invisibleWrapper) QueryContext(ctx context.Context, db dotsql.QueryerContext, name string, args ...interface{}) (Rows, error) {
	return w.DotSql.QueryContext(ctx, db, name, args...)
}

func (w *invisibleWrapper) Prepare(db dotsql.Preparer, name string) (Statement, error) {
	stmt, err := w.DotSql.Prepare(db, name)
	if err != nil {
		return nil, err
	}
	return &invisibleStatementWrapper{stmt}, nil
}

func (w *invisibleWrapper) PrepareContext(ctx context.Context, db dotsql.PreparerContext, name string) (Statement, error) {
	stmt, err := w.DotSql.PrepareContext(ctx, db, name)
	if err != nil {
		return nil, err
	}
	return &invisibleStatementWrapper{stmt}, nil
}

func (w *invisibleWrapper) WithData(data any) DotSql {
	withData := w.DotSql.WithData(data)
	return &invisibleWrapper{&withData}
}
