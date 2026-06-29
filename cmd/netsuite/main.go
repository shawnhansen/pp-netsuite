package main

import (
	"fmt"
	"os"

	"github.com/shawnhansen/pp-netsuite/internal/cli"
)

var version = "dev"

func main() {
	if err := cli.Execute(version); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(cli.ExitCode(err))
	}
}
