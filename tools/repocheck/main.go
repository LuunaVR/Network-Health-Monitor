// Command repocheck enforces the repository privacy, commit message and
// versioning rules. It is development tooling and is never shipped.
//
// Findings report a location and rule name only; matched values are never
// printed.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = `usage:
  repocheck privacy <dir>                    scan a snapshot directory
  repocheck history [--base rev] --head rev  scan commits, metadata and messages
  repocheck commit-msg <file>                check a message being committed
  repocheck commits [--verify-signatures] [--base rev] --head rev
                                             check introduced commit messages and signatures
  repocheck version [--base rev] [--head rev | --staged] [--allow-major]
                                             check VERSION format and increment
`

func main() {
	err := run(os.Args[1:], os.Stdout)
	var failed checkFailed
	switch {
	case err == nil:
	case errors.As(err, &failed):
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, "repocheck:", err)
		os.Exit(2)
	}
}

// checkFailed reports that a check ran to completion and found problems.
type checkFailed struct{ summary string }

func (c checkFailed) Error() string { return c.summary }

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "privacy":
		if len(args) != 1 {
			return errors.New(usage)
		}
		return runPrivacy(args[0], out)
	case "history":
		base, head, err := parseRange(cmd, args)
		if err != nil {
			return err
		}
		return runHistory(base, head, out)
	case "commit-msg":
		if len(args) != 1 {
			return errors.New(usage)
		}
		return runCommitMsg(args[0], out)
	case "commits":
		verify := len(args) > 0 && args[0] == "--verify-signatures"
		if verify {
			args = args[1:]
		}
		base, head, err := parseRange(cmd, args)
		if err != nil {
			return err
		}
		return runCommits(base, head, verify, out)
	case "version":
		fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
		base := fs.String("base", "", "revision to compare against")
		head := fs.String("head", "HEAD", "revision to check when not --staged")
		staged := fs.Bool("staged", false, "compare the index instead of HEAD")
		allowMajor := fs.Bool("allow-major", false, "accept an owner directed major increment")
		if err := fs.Parse(args); err != nil {
			return err
		}
		return runVersion(*base, *head, *staged, *allowMajor, out)
	default:
		return errors.New(usage)
	}
}

func parseRange(name string, args []string) (base, head string, err error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.StringVar(&base, "base", "", "exclusive base revision; empty scans all ancestors")
	fs.StringVar(&head, "head", "", "head revision")
	if err := fs.Parse(args); err != nil {
		return "", "", err
	}
	if head == "" || fs.NArg() != 0 {
		return "", "", errors.New(usage)
	}
	return base, head, nil
}

func report(out io.Writer, findings []Finding, what string) error {
	for _, f := range findings {
		fmt.Fprintln(out, f)
	}
	if len(findings) > 0 {
		return checkFailed{fmt.Sprintf("%s: %d finding(s)", what, len(findings))}
	}
	return nil
}
