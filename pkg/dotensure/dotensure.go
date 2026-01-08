package dotensure

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path"
	"testing"

	"github.com/kayrein/dotensure/internal"
	"github.com/qustavo/dotsql"
)

var file string

func init() {
	dir := os.Getenv("DOTENSURE_PATH")
	if dir != "" {
		stat, err := os.Stat(dir)
		if err != nil {
			log.Fatal("could not stat $DOTENSURE_PATH")
		}
		if !stat.IsDir() {
			log.Fatal("$DOTENSURE_PATH is not a directory")
		}
		file = path.Join(dir, fmt.Sprintf("dotensure.%d.jsonl", os.Getpid()))
	}
}

func NewDotEnsure(dot *dotsql.DotSql, tag string) DotSql {
	if testing.Testing() && file != "" {
		for k, _ := range dot.QueryMap() {
			record(internal.Event{Action: internal.ActionExpected, Tag: tag, Query: k})
		}
		return &DotSqlLoggingWrapper{tag, dot}
	}
	return &invisibleWrapper{dot}
}

func record(event internal.Event) {
	if file == "" {
		return
	}
	f, err := os.OpenFile(
		file,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return
	}
	defer f.Close()

	b, _ := json.Marshal(event)
	b = append(b, '\n')

	// single write syscall
	_, _ = f.Write(b)
}
