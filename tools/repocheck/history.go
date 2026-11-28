package main

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func repoRoot() (string, error) {
	out, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(strings.TrimSpace(string(out))), nil
}

// revList returns commits reachable from head but not base, oldest first.
// An empty base selects every ancestor of head.
func revList(base, head string) ([]string, error) {
	args := []string{"rev-list", "--reverse", head}
	if base != "" {
		args = append(args, "^"+base)
	}
	out, err := git(args...)
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}

type identity struct{ name, email string }

func (i identity) String() string { return i.name + " <" + i.email + ">" }

// githubWebFlow is the committer GitHub records for changes made in its web
// interface. It is accepted as a committer, never as an author.
var githubWebFlow = identity{"GitHub", "noreply@github.com"}

var githubNoreply = regexp.MustCompile(`^(?:[0-9]+\+)?([A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)@users\.noreply\.github\.com$`)

// githubIdentity reports whether id is a public GitHub login paired with its
// noreply address. Requiring the name to equal the login keeps real names
// and personal email addresses out of history.
func githubIdentity(id identity) bool {
	m := githubNoreply.FindStringSubmatch(id.email)
	return m != nil && strings.EqualFold(id.name, m[1])
}

// signed reports whether a raw commit object carries a signature header.
func signed(raw []byte) bool {
	header, _, _ := bytes.Cut(raw, []byte("\n\n"))
	for _, line := range bytes.Split(header, []byte("\n")) {
		if bytes.HasPrefix(line, []byte("gpgsig ")) || bytes.HasPrefix(line, []byte("gpgsig-sha256 ")) {
			return true
		}
	}
	return false
}

type commitInfo struct {
	author, committer identity
	message           string
}

func readCommit(sha string) (commitInfo, error) {
	out, err := git("show", "-s", "--format=%an%x00%ae%x00%cn%x00%ce%x00%B", sha)
	if err != nil {
		return commitInfo{}, err
	}
	parts := strings.SplitN(string(out), "\x00", 5)
	if len(parts) != 5 {
		return commitInfo{}, fmt.Errorf("unexpected commit format for %s", sha)
	}
	return commitInfo{
		author:    identity{parts[0], parts[1]},
		committer: identity{parts[2], parts[3]},
		message:   strings.TrimRight(parts[4], "\n"),
	}, nil
}

type changedBlob struct{ path, sha string }

// changedBlobs lists blobs added or modified by a commit, against every parent.
func changedBlobs(sha string) ([]changedBlob, error) {
	out, err := git("diff-tree", "-r", "-m", "--root", "--no-renames", "--no-commit-id", "-z", sha)
	if err != nil {
		return nil, err
	}
	fields := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	var blobs []changedBlob
	for i := 0; i+1 < len(fields); i += 2 {
		meta := strings.Fields(strings.TrimPrefix(fields[i], ":"))
		if len(meta) != 5 {
			return nil, fmt.Errorf("unexpected diff-tree output for %s", sha)
		}
		mode, blob, status := meta[1], meta[3], meta[4]
		if status == "D" || mode == "160000" {
			continue
		}
		blobs = append(blobs, changedBlob{path: fields[i+1], sha: blob})
	}
	return blobs, nil
}

func runHistory(base, head string, out io.Writer) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	s, err := newScanner(root)
	if err != nil {
		return err
	}
	commits, err := revList(base, head)
	if err != nil {
		return err
	}
	var findings []Finding
	scanned := map[string]bool{}
	for _, sha := range commits {
		short := sha[:12]
		info, err := readCommit(sha)
		if err != nil {
			return err
		}
		if !githubIdentity(info.author) {
			findings = append(findings, Finding{Path: short, Rule: "author-not-github-noreply"})
		}
		if !githubIdentity(info.committer) && info.committer != githubWebFlow {
			findings = append(findings, Finding{Path: short, Rule: "committer-not-github-noreply"})
		}
		findings = append(findings, s.ScanContent(short+":message", []byte(info.message))...)
		blobs, err := changedBlobs(sha)
		if err != nil {
			return err
		}
		for _, b := range blobs {
			label := short + ":" + b.path
			for _, f := range s.ScanPath(b.path) {
				f.Path = label
				findings = append(findings, f)
			}
			if scanned[b.sha] {
				continue
			}
			scanned[b.sha] = true
			data, err := git("cat-file", "blob", b.sha)
			if err != nil {
				return err
			}
			if len(data) > maxScanBytes {
				findings = append(findings, Finding{Path: label, Rule: "file-too-large"})
				continue
			}
			for _, f := range s.ScanFile(b.path, data) {
				f.Path = short + ":" + f.Path
				findings = append(findings, f)
			}
		}
	}
	if err := report(out, findings, "history privacy scan"); err != nil {
		return err
	}
	fmt.Fprintf(out, "history privacy scan: %d commit(s), no findings\n", len(commits))
	return nil
}
