package cli

import (
	"flag"
	"io"
	"slices"
)

const (
	binName = "goscan"
)

type Args struct {
	Host string
	Top int
}

func ParseArgs(args []string, writer io.Writer) (Args, error) {
	flagSet := flag.NewFlagSet(binName, flag.ContinueOnError)
	flagSet.SetOutput(writer)

	top := flagSet.Int("t", 0, "Scan the most commons ports")

	err := flagSet.Parse(args)
	if err != nil {
		return Args{}, err
	}

	if flagSet.NArg() != 1 {
		flagSet.Usage()
		return Args{}, &UnexpectedArgsError{LeftoverArgs: slices.Clone(flagSet.Args())}
	}

	host := flagSet.Arg(0)
	return Args{Host: host, Top: *top}, nil
}