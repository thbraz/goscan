package main

import (
	"fmt"
	"os"
	"time"
	
	"github.com/thbraz/goscan/internal/cli"
	"github.com/thbraz/goscan/internal/scanner"
)

func main() {
	start := time.Now()
	args, err := cli.ParseArgs(os.Args[1:], os.Stderr)
	if err != nil {
		os.Exit(cli.Report(err))
	}

	results := scanner.Scan(args.Host, args.Top)
	cli.ShowResults(os.Stdout, results)

	t := time.Now()
	fmt.Println()
	fmt.Printf("Time elapsed: %.2f seconds\n", t.Sub(start).Seconds())
}