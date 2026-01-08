package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/kayrein/dotensure/internal"
	"github.com/kayrein/dotensure/internal/directory"
	"github.com/kayrein/dotensure/internal/ignore"
	"github.com/kayrein/dotensure/internal/pipe"
)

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

	ignoreList, err := ignore.Read(ignoreFile)
	if err != nil {
		log.Fatal(err)
	}

	var parser internal.Parser

	if dir == nil || *dir == "" {
		parser = pipe.NewParser(os.Stdin)
	} else {
		parser = directory.NewParser(*dir)
	}

	coverage, err := parser.Parse()
	if err != nil {
		log.Fatal(err)
	}
	found, expected, err := coverage.FindDiffs(*verbose, ignoreList, os.Stdout)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d / %d expected queries\n", found, expected)
	if found < expected {
		os.Exit(1)
	}
}
