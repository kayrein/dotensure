package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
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

func parser(verbose bool, r io.Reader, w io.Writer, ignoreList IgnoreList) (int, int, error) {
	input := bufio.NewScanner(r)

	expectedQueries := make(map[string]string)
	executedQueries := make(map[string]string)

	for {
		cont := input.Scan()
		if !cont {
			break
		}
		var data JsonLogItem
		err := json.Unmarshal(input.Bytes(), &data)
		if err != nil {
			return 0, 0, fmt.Errorf("Make sure you run tests with -json (%v)", err)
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
				return 0, 0, fmt.Errorf("parser error: unexpected number of groups (%d)", len(groups))
			}
			switch action {
			case "Expected":
				if !ignoreList.Contains(query, tag) {
					if _, ok := expectedQueries[query]; !ok {
						expectedQueries[query] = tag
					}
				}
			case "Executed":
				if !ignoreList.Contains(query) {
					if _, ok := executedQueries[query]; !ok {
						executedQueries[query] = data.Test
					} else {
						executedQueries[query] = strings.Join([]string{executedQueries[query], data.Test}, ", ")
					}
				}
			}
		}
	}

	found := 0
	tagCounts := make(map[string]int)
	output := make([]string, 0)
	for expected, tag := range expectedQueries {
		if tests, ok := executedQueries[expected]; !ok {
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
			found++
		}
	}

	slices.Sort(output)
	for _, line := range output {
		_, err := fmt.Fprintln(w, line)
		if err != nil {
			return found, len(expectedQueries), err
		}
	}
	if len(output) > 0 {
		_, err := fmt.Fprintln(w)
		if err != nil {
			return found, len(expectedQueries), err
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
				return found, len(expectedQueries), err
			}
		}
		_, err := fmt.Fprintln(w)
		if err != nil {
			return found, len(expectedQueries), err
		}
	}

	return found, len(expectedQueries), nil
}

func main() {
	log.SetFlags(0)
	ignoreFile := flag.String("ignore", "", "file containing a list of queries to ignore")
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

	found, expected, err := parser(*verbose, os.Stdin, os.Stdout, ignoreList)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Found %d / %d expected queries\n", found, expected)
	if found < expected {
		os.Exit(1)
	}
}
