package pipe

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/kayrein/dotensure/internal"
)

type TestAction string

var (
	Run      TestAction = "run"
	Output   TestAction = "output"
	Pass     TestAction = "pass"
	Fail     TestAction = "fail"
	Start    TestAction = "start"
	Skip     TestAction = "skip"
	Pause    TestAction = "pause"
	Bench    TestAction = "bench"
	Continue TestAction = "cont"
)

type JsonLogItem struct {
	Time    time.Time
	Action  TestAction
	Test    string
	Output  string
	Elapsed *float64
}

var notedQuery = regexp.MustCompile(`(Expected|Executed)Query:\s+([^;]+)(?:;\s+(.+))?`)

type parser struct {
	r io.Reader
}

func NewParser(r io.Reader) internal.Parser {
	return &parser{r: r}
}

func (p *parser) Parse() (internal.Coverage, error) {
	input := bufio.NewScanner(p.r)

	output := internal.NewCoverage()
	lineNo := 0

	for {
		cont := input.Scan()
		lineNo++
		if !cont {
			break
		}
		var data JsonLogItem
		err := json.Unmarshal(input.Bytes(), &data)
		if err != nil {
			return output, fmt.Errorf("make sure you run tests with -json (%v) [line: %d]", err, lineNo)
		}
		if data.Action == Output {
			data.Output = strings.TrimSuffix(data.Output, "\\n")
			data.Output = strings.TrimSpace(data.Output)
			groups := notedQuery.FindStringSubmatch(data.Output)
			var action, query, tag string
			switch len(groups) {
			case 0:
				continue
			case 3:
				action, query = groups[1], groups[2]
			case 4:
				action, query, tag = groups[1], groups[2], groups[3]
			default:
				return output, fmt.Errorf("parser error: unexpected number of groups (%d) [line: %d]", len(groups), lineNo)
			}
			switch action {
			case "Expected":
				if _, ok := output.Expected[query]; !ok {
					output.Expected[query] = tag
				}
			case "Executed":
				if _, ok := output.Expected[query]; !ok {
					output.Executed[query] = data.Test
				} else {
					output.Executed[query] = strings.Join([]string{output.Executed[query], data.Test}, ", ")
				}
			}
		}
	}
	return output, nil
}
