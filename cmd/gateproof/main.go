package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		var exit exitError
		if errors.As(err, &exit) {
			os.Exit(exit.code)
		}
		// Host and internal failures are execution errors (§14 exit 4);
		// exit 1 is reserved for an unconfirmed threshold.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(4)
	}
}
