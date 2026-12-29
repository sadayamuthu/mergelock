// Command mergelock is a git-native merge gate that detects semantic
// conflicts between branches.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/sadayamuthu/mergelock/internal/verdict"
)

// version is set at release time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `usage: mergelock <command> [arguments]

commands:
  check <branchA> [branchB] [--format json|text|markdown] [--no-cache]
        compare two branches; branchB defaults to the configured target
  serve
        run the MCP server on stdio (tools: check, claims)
  version
        print version, git version and language adapters
`

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "mergelock:", err)
		os.Exit(verdict.ExitOperational)
	}
	os.Exit(run(context.Background(), os.Args[1:], dir, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, dir string, stdout, stderr io.Writer) (code int) {
	defer func() {
		if p := recover(); p != nil {
			fmt.Fprintln(stderr, "mergelock: internal error:", p)
			code = verdict.ExitOperational
		}
	}()
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return verdict.ExitOperational
	}
	switch args[0] {
	case "check":
		return runCheck(ctx, args[1:], dir, stdout, stderr)
	case "serve":
		return runServe(ctx, dir, stderr)
	case "version":
		return runVersion(stdout)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "mergelock: unknown command %q\n\n%s", args[0], usage)
	return verdict.ExitOperational
}
