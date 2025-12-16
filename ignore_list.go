package main

import (
	"bufio"
	"os"
)

type IgnoreList map[string]struct{}

func (i IgnoreList) Contains(items ...string) bool {
	for _, item := range items {
		if _, ok := i[item]; ok {
			return true
		}
	}
	return false
}

func readIgnoreList(filePath *string) (ignoreList IgnoreList, err error) {
	ignoreList = make(IgnoreList)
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
				ignoreList[line] = struct{}{}
			}
		}
	}
	return ignoreList, nil
}
