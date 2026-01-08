package directory

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/kayrein/dotensure/internal"
)

type parser struct {
	path string
}

func NewParser(path string) internal.Parser {
	return &parser{path: path}
}

func (p *parser) Parse() (internal.Coverage, error) {
	output := internal.NewCoverage()
	dir, err := os.ReadDir(p.path)
	if err != nil {
		return output, err
	}
	for _, file := range dir {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".jsonl") {
			continue
		}
		err = func() error {
			f, err := os.Open(filepath.Join(p.path, file.Name()))
			if err != nil {
				return err
			}
			defer f.Close()
			scanner := bufio.NewScanner(f)
			for scanner.Scan() {
				line := scanner.Text()
				var event internal.Event
				err = json.Unmarshal([]byte(line), &event)
				if err != nil {
					return err
				}
				if event.Action == internal.ActionExpected {
					output.Expected[event.Query] = event.Tag
				}
				if event.Action == internal.ActionExecuted {
					output.Executed[event.Query] = "ok"
				}
			}
			return nil
		}()
		if err != nil {
			return output, err
		}
	}
	return output, nil
}
