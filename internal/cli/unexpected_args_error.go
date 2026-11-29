package cli

import (
	"fmt"
	"strings"
)

type UnexpectedArgsError struct {
	LeftoverArgs []string
}

func (e *UnexpectedArgsError) Error() string {
    return fmt.Sprintf("unexpected arguments: %s", strings.Join(e.LeftoverArgs, ", "))
}