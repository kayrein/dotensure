package internal

import (
	"fmt"
	"io"
	"slices"

	"github.com/kayrein/dotensure/internal/ignore"
)

type Coverage struct {
	Expected map[string]string
	Executed map[string]string
}

func NewCoverage() Coverage {
	return Coverage{
		Expected: make(map[string]string),
		Executed: make(map[string]string),
	}
}

func (c Coverage) FindDiffs(verbose bool, ignore ignore.Ignore, w io.Writer) (int, int, error) {
	numExpected, numFound := 0, 0
	tagCounts := make(map[string]int)
	output := make([]string, 0)

	for expected, tag := range c.Expected {
		if ignore.Contains(expected, tag) {
			continue
		}
		numExpected++
		if tests, ok := c.Executed[expected]; !ok {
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
