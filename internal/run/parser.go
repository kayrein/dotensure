package run

import (
	"log"
	"os"
	"os/exec"

	"github.com/kayrein/dotensure/internal"
	"github.com/kayrein/dotensure/internal/directory"
)

type parser struct {
	runner  string
	args    []string
	keepDir bool
	verbose bool
}

func NewParser(runner string, args []string, keepDir, verbose bool) internal.Parser {
	return &parser{runner: runner, args: args, keepDir: keepDir, verbose: verbose}
}

func (p *parser) Parse() (internal.Coverage, error) {
	coverage := internal.NewCoverage()

	dir, err := os.MkdirTemp("", "dotensure-*")
	if err != nil {
		return coverage, err
	}
	if p.verbose {
		log.Printf("Test output: %s\n", dir)
		log.Printf("Running %v test %v\n", p.runner, p.args)
	}
	if !p.keepDir {
		defer func() {
			err = os.RemoveAll(dir)
			if err != nil {
				log.Fatal(err)
			}
		}()
	}

	env := append(os.Environ(),
		"DOTENSURE_PATH="+dir,
	)

	cmd := exec.Command(
		p.runner,
		append([]string{"test"}, p.args...)...,
	)
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		return coverage, err
	}

	dirParser := directory.NewParser(dir)
	return dirParser.Parse()
}
