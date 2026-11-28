package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
)

// Finding locates a prohibited value without revealing it.
type Finding struct {
	Path string
	Line int
	Rule string
}

func (f Finding) String() string {
	if f.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", f.Path, f.Line, f.Rule)
	}
	return fmt.Sprintf("%s: %s", f.Path, f.Rule)
}

// Scanner applies the project privacy rules. Its zero value applies only the
// built in rules.
type Scanner struct {
	// terms are lowercase private values from the local environment,
	// matched case insensitively on word boundaries.
	terms [][]byte
	// public are approved values masked before term matching, such as the
	// repository path, which contains the owner's public account name.
	public [][]byte
	allow  []allowEntry
}

type allowEntry struct {
	rule, pattern string
}

func (s *Scanner) allowed(rule, file string) bool {
	for _, a := range s.allow {
		if a.rule != rule {
			continue
		}
		if ok, _ := path.Match(a.pattern, file); ok {
			return true
		}
	}
	return false
}

// matcher finds candidate spans in content; accept filters candidates.
type matcher struct {
	rule   string
	re     *regexp.Regexp
	accept func(content []byte, start, end int) bool
}

var matchers = []matcher{
	{rule: "ipv4-address", re: regexp.MustCompile(`\d{1,3}(?:\.\d{1,3}){3}`), accept: prohibitedIPv4},
	{rule: "ipv6-address", re: regexp.MustCompile(`[0-9A-Fa-f]{0,4}(?::[0-9A-Fa-f]{0,4}){2,7}`), accept: prohibitedIPv6},
	{rule: "mac-address", re: regexp.MustCompile(`(?i)[0-9a-f]{2}(?:[:-][0-9a-f]{2}){5}|[0-9a-f]{4}\.[0-9a-f]{4}\.[0-9a-f]{4}`), accept: prohibitedMAC},
	{rule: "email-address", re: regexp.MustCompile(`(?i)[a-z0-9._%+-]+@[a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z]{2,}`), accept: prohibitedEmail},
	{rule: "user-home-path", re: regexp.MustCompile(`(?i)[a-z]:[\\/]+(?:users|documents and settings)[\\/]+[^\\/\s"'<>%$\{\}*|:]+`)},
	{rule: "user-home-path", re: regexp.MustCompile(`/(?:home|Users)/[^/\s"'<>$\{\}*|:]+`), accept: notURL},
	{rule: "windows-absolute-path", re: regexp.MustCompile(`(?i)[a-z]:[\\/]+[a-z0-9 _.()-]*[a-z0-9_]`), accept: driveLetterStart},
	{rule: "unc-path", re: regexp.MustCompile(`\\\\[A-Za-z0-9][A-Za-z0-9._-]*\\[A-Za-z0-9$._-]+`)},
	{rule: "discord-webhook", re: regexp.MustCompile(`(?i)discord(?:app)?\.com/api(?:/v\d+)?/webhooks/\d+/[A-Za-z0-9_-]+`)},
	{rule: "private-key", re: regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----`)},
	{rule: "credential-header", re: regexp.MustCompile(`(?i)authorization["']?\s*[:=]\s*["']?(?:bearer|basic|token|bot)\s+[A-Za-z0-9._~+/=-]{8,}`)},
	{rule: "credential-header", re: regexp.MustCompile(`(?im)^\s*(?:set-)?cookie\s*:\s*[^\s=;<]+=[^\s;<]{8,}`)},
	{rule: "private-hostname", re: regexp.MustCompile(`\b[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9-]+)*\.(?:local|lan|home\.arpa|internal|localdomain|intranet|corp)\b`), accept: prohibitedHostname},
	{rule: "device-identifier", re: regexp.MustCompile(`(?i)\b(?:serial(?:[ _-]?(?:number|no))?|machine[ _-]?id|boot[ _-]?id)["']?\s*[:=]\s*["']?[0-9a-f-]{8,}`)},
}

// Documentation, reserved and approved public addresses (see docs/privacy.md).
// 0.0.0.0/8 never identifies a host and also covers four part version numbers.
var allowedPrefixes = mustPrefixes(
	"0.0.0.0/8", "127.0.0.0/8",
	"192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24",
	"1.1.1.1/32", "8.8.8.8/32", "9.9.9.9/32", "208.67.222.222/32",
	"::/128", "::1/128", "2001:db8::/32",
)

func mustPrefixes(values ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(values))
	for i, v := range values {
		out[i] = netip.MustParsePrefix(v)
	}
	return out
}

func allowedAddr(a netip.Addr) bool {
	for _, p := range allowedPrefixes {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isHex(c byte) bool   { return isDigit(c) || (c|0x20 >= 'a' && c|0x20 <= 'f') }
func isAlnum(c byte) bool { return isDigit(c) || (c|0x20 >= 'a' && c|0x20 <= 'z') }
func at(b []byte, i int) byte {
	if i < 0 || i >= len(b) {
		return 0
	}
	return b[i]
}

func prohibitedIPv4(b []byte, start, end int) bool {
	// Skip longer dotted sequences such as version numbers and OIDs.
	if prev := at(b, start-1); isDigit(prev) || prev == '.' {
		return false
	}
	if next := at(b, end); isDigit(next) || (next == '.' && isDigit(at(b, end+1))) {
		return false
	}
	addr, err := netip.ParseAddr(string(b[start:end]))
	return err == nil && !allowedAddr(addr)
}

func prohibitedIPv6(b []byte, start, end int) bool {
	if prev := at(b, start-1); isAlnum(prev) || prev == ':' || prev == '.' {
		return false
	}
	if next := at(b, end); isAlnum(next) || next == ':' || next == '.' {
		return false
	}
	text := string(b[start:end])
	if !strings.Contains(text, "::") && strings.Count(text, ":") != 7 {
		return false
	}
	addr, err := netip.ParseAddr(text)
	return err == nil && addr.Is6() && !allowedAddr(addr)
}

func prohibitedMAC(b []byte, start, end int) bool {
	if prev := at(b, start-1); isHex(prev) || prev == ':' || prev == '-' || prev == '.' {
		return false
	}
	if next := at(b, end); isHex(next) || next == ':' || next == '-' || (next == '.' && isHex(at(b, end+1))) {
		return false
	}
	mac := strings.ToLower(string(b[start:end]))
	if strings.Count(mac, ":") > 0 && strings.Count(mac, "-") > 0 {
		return false
	}
	digits := strings.NewReplacer(":", "", "-", "", ".", "").Replace(mac)
	switch {
	case digits == "000000000000", digits == "ffffffffffff":
		return false
	case strings.HasPrefix(digits, "00005e0053"): // RFC 7042 documentation range
		return false
	}
	return true
}

var exampleDomains = []string{"example.com", "example.org", "example.net"}
var exampleSuffixes = []string{".example", ".invalid", ".test", ".localhost"}

func isExampleDomain(domain string) bool {
	domain = strings.ToLower(domain)
	for _, d := range exampleDomains {
		if domain == d || strings.HasSuffix(domain, "."+d) {
			return true
		}
	}
	for _, s := range exampleSuffixes {
		if strings.HasSuffix(domain, s) {
			return true
		}
	}
	return false
}

// publicEmails are platform system addresses, not personal contacts.
var publicEmails = map[string]bool{"noreply@github.com": true}

func prohibitedEmail(b []byte, start, end int) bool {
	email := strings.ToLower(string(b[start:end]))
	_, domain, _ := strings.Cut(email, "@")
	return !publicEmails[email] && !isExampleDomain(domain)
}

func prohibitedHostname(b []byte, start, end int) bool {
	host := string(b[start:end])
	if prev := at(b, start-1); prev == '-' || prev == '.' || prev == '@' {
		return false // part of a larger name or an email, handled elsewhere
	}
	return !deviceHostname.MatchString(host)
}

// deviceHostname is the product's own mDNS name, including collision suffixes.
var deviceHostname = regexp.MustCompile(`^network-health-monitor(?:-[a-z0-9]+)?\.local$`)

// driveLetterStart rejects drive patterns inside words or URLs, such as a
// URL scheme.
func driveLetterStart(b []byte, start, end int) bool {
	return !isAlnum(at(b, start-1)) && notURL(b, start, end)
}

// notURL rejects paths that belong to a URL, such as example.com/home/page.
func notURL(b []byte, start, _ int) bool {
	i := start
	for i > 0 && !isSpaceOrQuote(b[i-1]) {
		i--
	}
	token := b[i:start]
	return !bytes.Contains(token, []byte("://")) && !bytes.ContainsAny(token, ".")
}

func isSpaceOrQuote(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '"' || c == '\'' || c == '`' || c == '(' || c == '=' || c == ','
}

// ScanContent applies content rules to data. name is used for reporting and
// allowlist lookups only.
func (s *Scanner) ScanContent(name string, data []byte) []Finding {
	var out []Finding
	add := func(rule string, offset int) {
		if !s.allowed(rule, name) {
			out = append(out, Finding{Path: name, Line: lineOf(data, offset), Rule: rule})
		}
	}
	for _, m := range matchers {
		for _, loc := range m.re.FindAllIndex(data, -1) {
			start, end := loc[0], loc[1]
			if m.accept == nil || m.accept(data, start, end) {
				add(m.rule, start)
			}
		}
	}
	for _, offset := range s.termMatches(data) {
		add("private-term", offset)
	}
	return out
}

func lineOf(data []byte, offset int) int {
	return bytes.Count(data[:offset], []byte{'\n'}) + 1
}

func (s *Scanner) termMatches(data []byte) []int {
	if len(s.terms) == 0 {
		return nil
	}
	lower := bytes.ToLower(data)
	for _, p := range s.public {
		for i := 0; ; {
			j := bytes.Index(lower[i:], p)
			if j < 0 {
				break
			}
			copy(lower[i+j:i+j+len(p)], bytes.Repeat([]byte{' '}, len(p)))
			i += j + len(p)
		}
	}
	var offsets []int
	for _, t := range s.terms {
		for i := 0; ; {
			j := bytes.Index(lower[i:], t)
			if j < 0 {
				break
			}
			start, end := i+j, i+j+len(t)
			if !isAlnum(at(lower, start-1)) && !isAlnum(at(lower, end)) {
				offsets = append(offsets, start)
			}
			i = start + 1
		}
	}
	return offsets
}

// genericNames are account and host names too common to treat as private.
var genericNames = map[string]bool{
	"root": true, "admin": true, "administrator": true, "user": true, "runner": true,
	"pi": true, "ubuntu": true, "debian": true, "vscode": true, "codespace": true,
	"docker": true, "builder": true, "default": true, "guest": true, "localhost": true,
}

// AddTerm registers a private value. Short and generic values are ignored
// because they would match ordinary text.
func (s *Scanner) AddTerm(term string) {
	term = strings.ToLower(strings.TrimSpace(term))
	if len(term) < 3 || genericNames[term] {
		return
	}
	for _, t := range s.terms {
		if string(t) == term {
			return
		}
	}
	s.terms = append(s.terms, []byte(term))
}

// AddPublic registers an approved public value that may contain a term.
func (s *Scanner) AddPublic(value string) {
	if value = strings.ToLower(strings.TrimSpace(value)); value != "" {
		s.public = append(s.public, []byte(value))
	}
}

// loadAllowlist reads "rule path-pattern # reason" lines. A reason is
// mandatory so every exception documents why it was approved.
func (s *Scanner) loadAllowlist(file string) error {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	for n, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		entry, reason, _ := strings.Cut(line, "#")
		fields := strings.Fields(entry)
		if len(fields) != 2 || strings.TrimSpace(reason) == "" {
			return fmt.Errorf("%s:%d: expected 'rule path-pattern # reason'", file, n+1)
		}
		if _, err := path.Match(fields[1], ""); err != nil {
			return fmt.Errorf("%s:%d: %v", file, n+1, err)
		}
		s.allow = append(s.allow, allowEntry{rule: fields[0], pattern: fields[1]})
	}
	return nil
}

// loadLines returns non-comment lines of an optional file.
func loadLines(file string) ([]string, error) {
	f, err := os.Open(file)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines, sc.Err()
}

// newScanner builds a scanner with environment derived private terms, the
// optional untracked local terms file and the reviewed allowlist.
func newScanner(repoRoot string) (*Scanner, error) {
	s := &Scanner{}
	for _, key := range []string{"USERNAME", "USER", "LOGNAME", "COMPUTERNAME", "HOSTNAME", "USERDOMAIN"} {
		s.AddTerm(os.Getenv(key))
	}
	if host, err := os.Hostname(); err == nil {
		s.AddTerm(host)
	}
	if home, err := os.UserHomeDir(); err == nil {
		s.AddTerm(path.Base(strings.ReplaceAll(home, `\`, "/")))
	}
	// A GitHub login with its noreply address is already public in commit
	// metadata; any other configured name or email is treated as private.
	var gitID identity
	if v, err := exec.Command("git", "config", "--global", "--get", "user.name").Output(); err == nil {
		gitID.name = strings.TrimSpace(string(v))
	}
	if v, err := exec.Command("git", "config", "--global", "--get", "user.email").Output(); err == nil {
		gitID.email = strings.TrimSpace(string(v))
	}
	if githubIdentity(gitID) {
		s.AddPublic(gitID.name)
		s.AddPublic(gitID.email)
	} else {
		s.AddTerm(gitID.name)
		s.AddTerm(gitID.email)
	}
	local, err := loadLines(path.Join(repoRoot, ".privacy-terms.local"))
	if err != nil {
		return nil, err
	}
	for _, t := range append(local, strings.Split(os.Getenv("NHM_PRIVACY_TERMS"), "\n")...) {
		s.AddTerm(t)
	}
	for _, v := range []string{"github.com/LuunaVR/Network-Health-Monitor", "LuunaVR/Network-Health-Monitor"} {
		s.AddPublic(v)
	}
	return s, s.loadAllowlist(path.Join(repoRoot, ".privacy", "allowlist"))
}
