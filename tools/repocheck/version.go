package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var semverPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type semver [3]int

func (v semver) String() string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

// parseVersionFile accepts exactly one MAJOR.MINOR.PATCH line.
func parseVersionFile(content string) (semver, error) {
	line := strings.TrimSuffix(content, "\n")
	m := semverPattern.FindStringSubmatch(line)
	if m == nil || strings.Contains(line, "\n") {
		return semver{}, fmt.Errorf("VERSION must contain a single MAJOR.MINOR.PATCH line")
	}
	var v semver
	for i := range v {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return semver{}, fmt.Errorf("VERSION component out of range")
		}
		v[i] = n
	}
	return v, nil
}

// applicationPath reports whether a change ships in the product and so
// requires a version increment. Documentation, CI and development tooling
// do not.
func applicationPath(p string) bool {
	for _, prefix := range []string{"cmd/", "internal/", "web/", "image/", "vps-agent/", "packaging/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return p == "go.mod" || p == "go.sum" || (!strings.Contains(p, "/") && strings.HasSuffix(p, ".go"))
}

// checkIncrement validates the step from old to next for a change set.
func checkIncrement(old, next semver, appChanged, allowMajor bool) error {
	if next == old {
		if appChanged {
			return fmt.Errorf("application code changed but VERSION is still %s", old)
		}
		return nil
	}
	valid := []semver{{old[0], old[1], old[2] + 1}, {old[0], old[1] + 1, 0}}
	if allowMajor {
		valid = append(valid, semver{old[0] + 1, 0, 0})
	} else if next[0] != old[0] {
		return fmt.Errorf("major version changes require explicit owner direction")
	}
	for _, v := range valid {
		if next == v {
			return nil
		}
	}
	return fmt.Errorf("VERSION %s is not a single patch or minor increment from %s", next, old)
}

func runVersion(base, head string, staged, allowMajor bool, out io.Writer) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	var content []byte
	if staged {
		content, err = git("show", ":VERSION")
	} else if base != "" {
		content, err = git("show", head+":VERSION")
	} else {
		content, err = os.ReadFile(filepath.Join(root, "VERSION"))
	}
	if err != nil {
		return err
	}
	next, err := parseVersionFile(string(content))
	if err != nil {
		return checkFailed{err.Error()}
	}
	if staged && base == "" {
		if _, err := git("rev-parse", "--verify", "--quiet", "HEAD"); err == nil {
			base = "HEAD"
		}
	}
	if base == "" {
		fmt.Fprintf(out, "version check: %s\n", next)
		return nil
	}
	diffArgs := []string{"diff", "--name-only", "--no-renames", "-z"}
	if staged {
		diffArgs = append(diffArgs, "--cached", base)
	} else {
		diffArgs = append(diffArgs, base, head)
	}
	changed, err := git(diffArgs...)
	if err != nil {
		return err
	}
	appChanged := false
	for _, p := range strings.Split(string(changed), "\x00") {
		appChanged = appChanged || applicationPath(p)
	}
	oldContent, err := git("show", base+":VERSION")
	if err != nil {
		// The base predates the VERSION file; nothing to compare against.
		fmt.Fprintf(out, "version check: %s\n", next)
		return nil
	}
	old, err := parseVersionFile(string(oldContent))
	if err != nil {
		return checkFailed{"base " + err.Error()}
	}
	if err := checkIncrement(old, next, appChanged, allowMajor); err != nil {
		return checkFailed{err.Error()}
	}
	fmt.Fprintf(out, "version check: %s (base %s)\n", next, old)
	return nil
}
