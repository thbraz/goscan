package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/thbraz/goscan/internal/scanner"
)

const (
	binName = "goscan"
)

type Args struct {
	Host    string
	Top     int
	Timeout int
}

func ParseArgs(args []string, writer io.Writer) (Args, error) {
	flagSet := flag.NewFlagSet(binName, flag.ContinueOnError)
	flagSet.SetOutput(writer)

	top := flagSet.Int("p", 0, "Scan the most commons ports")
	timeout := flagSet.Int("t", 1, "Define timeout of connection")

	err := flagSet.Parse(args)
	if err != nil {
		return Args{}, err
	}

	if flagSet.NArg() != 1 {
		flagSet.Usage()
		return Args{}, &UnexpectedArgsError{LeftoverArgs: slices.Clone(flagSet.Args())}
	}

	host := flagSet.Arg(0)
	return Args{Host: host, Top: *top, Timeout: *timeout}, nil
}

func ShowResults(writer io.Writer, results []scanner.DialResult) {
	for _, res := range results {
		if res.Open {
			fmt.Fprintf(writer, "Porta %-5d OPEN\n", res.Port)
		}
	}
}

func Report(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}

	errAs, ok := errors.AsType[*UnexpectedArgsError](err)
	if ok {
		fmt.Fprintln(os.Stderr, errAs)
	}

	return 2
}

func PrintTimeElapsed(writer io.Writer, timeElapsed time.Duration) {
	fmt.Fprintf(writer, "Time elapsed: %.2f seconds\n", timeElapsed.Seconds())
}
