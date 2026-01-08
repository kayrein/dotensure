package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

type TestOutput struct {
	Expected map[string]string
	Executed map[string]string
}

func pipeParser(r io.Reader) (TestOutput, error) {
	input := bufio.NewScanner(r)

	output := TestOutput{
		Expected: make(map[string]string),
		Executed: make(map[string]string),
	}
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

func dirParser(path string) (TestOutput, error) {
	output := TestOutput{
		Expected: make(map[string]string),
		Executed: make(map[string]string),
	}
	dir, err := os.ReadDir(path)
	if err != nil {
		return output, err
	}
	for _, file := range dir {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".jsonl") {
			continue
		}
		err = func() error {
			f, err := os.Open(filepath.Join(path, file.Name()))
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

func findDiffs(verbose bool, ignore IgnoreList, results TestOutput, w io.Writer) (int, int, error) {
	numExpected, numFound := 0, 0
	tagCounts := make(map[string]int)
	output := make([]string, 0)

	for expected, tag := range results.Expected {
		if ignore.Contains(expected, tag) {
			continue
		}
		numExpected++
		if tests, ok := results.Executed[expected]; !ok {
			tagSuffix := ""
			if tag != "" {
				tagSuffix = "."
			}
			tagCounts[tag]++
			output = append(output, fmt.Sprintf("Expected query not executed: %s%s%s", tag, tagSuffix, expected))
		} else {
			if verbose {
				output = append(output, fmt.Sprintf("Executed query: %s by %s", expected, tests))
			}
			numFound++
		}
	}

	slices.Sort(output)
	for _, line := range output {
		_, err := fmt.Fprintln(w, line)
		if err != nil {
			return numFound, numExpected, err
		}
	}
	if len(output) > 0 {
		_, err := fmt.Fprintln(w)
		if err != nil {
			return numFound, numExpected, err
		}
	}

	if len(tagCounts) > 1 {
		output = make([]string, 0)
		for tag, count := range tagCounts {
			output = append(output, fmt.Sprintf("%s: %d", tag, count))
		}
		slices.Sort(output)
		for _, line := range output {
			_, err := fmt.Fprintln(w, line)
			if err != nil {
				return numFound, numExpected, err
			}
		}
		_, err := fmt.Fprintln(w)
		if err != nil {
			return numFound, numExpected, err
		}
	}

	return numFound, numExpected, nil
}

func main() {
	log.SetFlags(0)
	ignoreFile := flag.String("ignore", "", "file containing a list of queries to ignore")
	dir := flag.String("dir", "", "directory containing a list of test results")
	verbose := flag.Bool("verbose", false, "Verbose output")
	printVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *printVersion {
		fmt.Printf("dotensure %s\n", version)
		return
	}

	ignoreList, err := readIgnoreList(ignoreFile)
	if err != nil {
		log.Fatal(err)
	}

	var output TestOutput

	if dir == nil || *dir == "" {
		output, err = pipeParser(os.Stdin)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		output, err = dirParser(*dir)
		if err != nil {
			log.Fatal(err)
		}
	}
	found, expected, err := findDiffs(*verbose, ignoreList, output, os.Stdout)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d / %d expected queries\n", found, expected)
	if found < expected {
		os.Exit(1)
	}
}
