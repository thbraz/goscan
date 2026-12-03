package main

import (
	"fmt"
	"os"
	
	"github.com/thbraz/goscan/internal/cli"
	"github.com/thbraz/goscan/internal/scanner"
)

func main() {
	args, err := cli.ParseArgs(os.Args[1:], os.Stderr)
	if err != nil {
		os.Exit(cli.Report(err))
	}

	results, timeElapsed := scanner.Run(args.Host, args.Top, args.Timeout)
	cli.ShowResults(os.Stdout, results)
	
	fmt.Println()
	cli.PrintTimeElapsed(os.Stderr, timeElapsed)
}
