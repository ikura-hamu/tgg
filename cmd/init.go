package cmd

import (
	"flag"
	"fmt"

	"github.com/ikura-hamu/tgg/repository"
)

func InitCmd(args []string) error {
	initFlag := flag.NewFlagSet("init", flag.ExitOnError)

	path := initFlag.String("path", ".", "where to create the repository.")

	err := initFlag.Parse(args)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}

	err = repository.CreateRepository(*path)
	if err != nil {
		return fmt.Errorf("create repository: %w", err)
	}

	return nil
}
