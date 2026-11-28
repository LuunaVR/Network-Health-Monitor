package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const maxCommitWords = 7

var commitSubject = regexp.MustCompile(`^(feat|fix|chore|docs|test|refactor|ci|build|perf|style|revert)(\([a-z0-9-]+\))?: [a-z0-9]`)

// checkCommitMessage returns every rule the message breaks.
func checkCommitMessage(msg string) []string {
	msg = strings.TrimRight(msg, "\r\n")
	var problems []string
	if msg == "" {
		return []string{"message is empty"}
	}
	if strings.Contains(msg, "\n") {
		problems = append(problems, "message must be a single line without body or trailers")
	}
	for _, r := range msg {
		if r < 0x20 || r > 0x7e {
			problems = append(problems, "message must contain printable ASCII only, no emoji")
			break
		}
	}
	if msg != strings.ToLower(msg) {
		problems = append(problems, "message must be entirely lowercase")
	}
	if !commitSubject.MatchString(msg) {
		problems = append(problems, "message must start with a conventional prefix such as 'feat: '")
	}
	words := strings.Fields(msg)
	if len(words) > maxCommitWords {
		problems = append(problems, fmt.Sprintf("message has %d words; the limit is %d including the prefix", len(words), maxCommitWords))
	}
	if strings.Join(words, " ") != msg {
		problems = append(problems, "words must be separated by single spaces")
	}
	if last := msg[len(msg)-1]; !isAlnum(last) {
		problems = append(problems, "message must not end with punctuation")
	}
	return problems
}

// cleanEditorMessage removes the comments and scissors section Git adds
// when it opens an editor.
func cleanEditorMessage(raw string) string {
	var kept []string
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "# ") && strings.Contains(line, ">8") {
			break
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		kept = append(kept, strings.TrimRight(line, " \t"))
	}
	return strings.Trim(strings.Join(kept, "\n"), "\n")
}

func runCommitMsg(file string, out io.Writer) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	msg := cleanEditorMessage(string(raw))
	var findings []Finding
	for _, p := range checkCommitMessage(msg) {
		findings = append(findings, Finding{Path: "commit message", Rule: p})
	}
	root, err := repoRoot()
	if err != nil {
		return err
	}
	s, err := newScanner(root)
	if err != nil {
		return err
	}
	findings = append(findings, s.ScanContent("commit message", []byte(msg))...)
	return report(out, findings, "commit message check")
}

// runCommits checks message format and signature presence for every
// introduced commit. verify also checks signatures cryptographically, which
// needs the signer's public key and so runs locally rather than in CI.
func runCommits(base, head string, verify bool, out io.Writer) error {
	commits, err := revList(base, head)
	if err != nil {
		return err
	}
	var findings []Finding
	for _, sha := range commits {
		info, err := readCommit(sha)
		if err != nil {
			return err
		}
		for _, p := range checkCommitMessage(info.message) {
			findings = append(findings, Finding{Path: sha[:12], Rule: p})
		}
		raw, err := git("cat-file", "commit", sha)
		if err != nil {
			return err
		}
		if !signed(raw) {
			findings = append(findings, Finding{Path: sha[:12], Rule: "commit is not signed"})
		} else if verify {
			status, err := git("log", "-1", "--format=%G?", sha)
			if err != nil {
				return err
			}
			if s := strings.TrimSpace(string(status)); s != "G" && s != "U" {
				findings = append(findings, Finding{Path: sha[:12], Rule: "commit signature is not valid (status " + s + ")"})
			}
		}
	}
	if err := report(out, findings, "commit format check"); err != nil {
		return err
	}
	fmt.Fprintf(out, "commit format check: %d commit(s) passed\n", len(commits))
	return nil
}
