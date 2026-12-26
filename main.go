package main

import (
	"fmt"
	"os"

	"github.com/ikura-hamu/tgg/cmd"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Subcommand not found.")
		os.Exit(1)
	}

	subCmd := args[0]
	var cmdFn func([]string) error
	switch subCmd {
	case "init":
		cmdFn = cmd.InitCmd
	default:
		fmt.Fprintf(os.Stderr, "Unknown subcommand: %s\n", subCmd)
		os.Exit(1)
	}

	if cmdFn != nil {
		err := cmdFn(args[1:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s failed: %v", subCmd, err)
			os.Exit(1)
		}
	}

}
