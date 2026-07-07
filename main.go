package main

import (
	"fmt"
	"os"
	"strings"
)

type options struct {
	JSON bool
}

var errHelp = fmt.Errorf("help requested")

func parseOptions(args []string) (options, []string, error) {
	opts := options{}
	var paths []string
	for _, arg := range args {
		switch {
		case arg == "--json":
			opts.JSON = true
		case arg == "-h" || arg == "--help":
			return opts, nil, errHelp
		case strings.HasPrefix(arg, "-"):
			return opts, nil, fmt.Errorf("unknown flag %s", arg)
		default:
			paths = append(paths, arg)
		}
	}
	if len(paths) == 0 {
		return opts, nil, fmt.Errorf("at least one path is required")
	}
	return opts, paths, nil
}

func main() {
	opts, paths, err := parseOptions(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokcount:", err)
		os.Exit(2)
	}
	fmt.Fprintf(os.Stdout, "tokcount: %d path(s), json=%v\n", len(paths), opts.JSON)
}
