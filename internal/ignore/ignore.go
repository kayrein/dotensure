package ignore

import (
	"bufio"
	"os"
)

type Ignore map[string]struct{}

func (i Ignore) Contains(items ...string) bool {
	for _, item := range items {
		if _, ok := i[item]; ok {
			return true
		}
	}
	return false
}

func Read(filePath *string) (ignore Ignore, err error) {
	ignore = make(Ignore)
	var file *os.File
	if filePath != nil && *filePath != "" {
		file, err = os.Open(*filePath)
		if err != nil {
			return
		}
		defer func() {
			err = file.Close()
		}()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			if line != "" {
				ignore[line] = struct{}{}
			}
		}
	}
	return ignore, nil
}
