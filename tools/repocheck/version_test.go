package main

import "testing"

func TestParseVersionFile(t *testing.T) {
	if v, err := parseVersionFile("0.1.0\n"); err != nil || v != (semver{0, 1, 0}) {
		t.Fatalf("got %v, %v", v, err)
	}
	for _, bad := range []string{"", "0.1", "v0.1.0", "01.1.0", "0.1.0-rc1", "0.1.0\n0.2.0\n", " 0.1.0"} {
		if _, err := parseVersionFile(bad); err == nil {
			t.Errorf("%q: expected error", bad)
		}
	}
}

func TestApplicationPath(t *testing.T) {
	for _, p := range []string{"cmd/monitor/main.go", "internal/probe/icmp.go", "web/app.js", "go.mod", "version.go"} {
		if !applicationPath(p) {
			t.Errorf("%s should require a version increment", p)
		}
	}
	for _, p := range []string{"docs/architecture.md", "README.md", ".github/workflows/ci.yml", "scripts/check.sh", "tools/repocheck/main.go", "VERSION"} {
		if applicationPath(p) {
			t.Errorf("%s should not require a version increment", p)
		}
	}
}

func TestCheckIncrement(t *testing.T) {
	base := semver{0, 1, 4}
	cases := []struct {
		next       semver
		app, major bool
		ok         bool
	}{
		{semver{0, 1, 4}, false, false, true},
		{semver{0, 1, 4}, true, false, false},
		{semver{0, 1, 5}, true, false, true},
		{semver{0, 2, 0}, true, false, true},
		{semver{0, 2, 1}, true, false, false},
		{semver{0, 1, 6}, true, false, false},
		{semver{0, 1, 3}, true, false, false},
		{semver{1, 0, 0}, true, false, false},
		{semver{1, 0, 0}, true, true, true},
	}
	for _, tc := range cases {
		err := checkIncrement(base, tc.next, tc.app, tc.major)
		if (err == nil) != tc.ok {
			t.Errorf("%s -> %s app=%v major=%v: err=%v", base, tc.next, tc.app, tc.major, err)
		}
	}
}
