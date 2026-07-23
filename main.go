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
		if err == errHelp {
			fmt.Fprintln(os.Stderr, "usage: tokcount [--json] PATH...")
			return
		}
		fmt.Fprintln(os.Stderr, "tokcount:", err)
		os.Exit(2)
	}
	report, err := summarizePaths(paths)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokcount:", err)
		os.Exit(1)
	}
	if opts.JSON {
		err = writeJSON(os.Stdout, report)
	} else {
		err = writeTable(os.Stdout, report)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokcount:", err)
		os.Exit(1)
	}
}
