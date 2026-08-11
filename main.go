package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	budget := fs.Int("budget", defaultBudget, "token budget for the context block")
	timeout := fs.Duration("timeout", 5*time.Second, "HTTP timeout for --url")
	var urls stringList
	fs.Var(&urls, "url", "extra snippet URL; repeatable")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: ctxpack <snippets-dir> --budget 2048 [--url URL]")
		return 2
	}
	snippets, err := LoadDir(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "load: %v\n", err)
		return 1
	}
	for _, rawURL := range urls {
		s, err := FetchSnippet(rawURL, *timeout)
		if err != nil {
			fmt.Fprintf(stderr, "fetch: %v\n", err)
			return 1
		}
		snippets = append(snippets, s)
	}
	if len(snippets) == 0 {
		fmt.Fprintln(stderr, "no snippets found")
		return 1
	}
	selected, err := Pack(snippets, *budget)
	if err != nil {
		fmt.Fprintf(stderr, "pack: %v\n", err)
		return 2
	}
	if len(selected) == 0 {
		fmt.Fprintln(stderr, "budget too small for any snippet")
		return 1
	}
	fmt.Fprint(stdout, Render(selected, *budget))
	return 0
}
