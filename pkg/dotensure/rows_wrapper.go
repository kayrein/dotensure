package dotensure

import "github.com/kayrein/dotensure/internal"

type rowsWrapper struct {
	tag       string
	queryName string
	Rows
}

func (w *rowsWrapper) Scan(dest ...any) error {
	record(internal.Event{Action: internal.ActionExecuted, Tag: w.tag, Query: w.queryName})
	return w.Rows.Scan(dest...)
}
