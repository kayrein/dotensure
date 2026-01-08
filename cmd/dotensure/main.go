package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/kayrein/dotensure/internal"
	"github.com/kayrein/dotensure/internal/directory"
	"github.com/kayrein/dotensure/internal/ignore"
	"github.com/kayrein/dotensure/internal/pipe"
	"github.com/kayrein/dotensure/internal/run"
)

func Fatal(err error) {
	var ee *exec.ExitError
	outputErr := log.Output(2, err.Error())
	if outputErr != nil {
		log.Fatal(outputErr)
	}
	if errors.As(err, &ee) {
		os.Exit(ee.ExitCode())
	}
	os.Exit(1)
}

func main() {
	log.SetFlags(0)
	ignoreFile := flag.String("ignore", "", "file containing a list of queries to ignore")
	dir := flag.String("dir", "", "directory containing a list of test results")
	verbose := flag.Bool("verbose", false, "Verbose output")
	runner := flag.String("runner", "go", "test runner to use (e.g. go or encore)")
	printVersion := flag.Bool("version", false, "print the version and exit")
	keepDir := flag.Bool("keep-dir", false, "keep temporary directory")
	flag.Parse()

	if *printVersion {
		fmt.Printf("dotensure %s\n", internal.Version)
		return
	}

	ignoreList, err := ignore.Read(ignoreFile)
	if err != nil {
		Fatal(err)
	}

	var parser internal.Parser

	fi, err := os.Stdin.Stat()
	if err != nil {
		panic(err)
	}

	if (fi.Mode() & os.ModeNamedPipe) != 0 {
		parser = pipe.NewParser(os.Stdin)
	} else if *dir != "" {
		parser = directory.NewParser(*dir)
	} else {
		parser = run.NewParser(*runner, flag.Args(), *keepDir, *verbose)
	}

	coverage, err := parser.Parse()
	if err != nil {
		Fatal(err)
	}
	found, expected, err := coverage.FindDiffs(*verbose, ignoreList, os.Stdout)
	if err != nil {
		Fatal(err)
	}

	fmt.Printf("Found %d / %d expected queries\n", found, expected)
	if found < expected {
		os.Exit(1)
	}
}
