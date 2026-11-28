package main

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"strings"
	"testing"
)

// Synthetic prohibited values are assembled at runtime so this file never
// contains a literal that the scanner itself would report.
func join(parts ...string) string { return strings.Join(parts, "") }

func rules(findings []Finding) []string {
	var out []string
	for _, f := range findings {
		out = append(out, f.Rule)
	}
	return out
}

func TestScanContentDetectsProhibitedValues(t *testing.T) {
	cases := []struct {
		name, content, rule string
	}{
		{"private ipv4", "gateway " + join("192.", "168.", "1.", "1"), "ipv4-address"},
		{"public ipv4", "vps " + join("45.", "33.", "32.", "156") + ":5201", "ipv4-address"},
		{"link local ipv6", "addr " + join("fe80", "::", "1ff:fe23:4567:890a") + "%eth0", "ipv6-address"},
		{"global ipv6", "[" + join("2a01:4f8", "::", "1") + "]:443", "ipv6-address"},
		{"mac colon", "hw " + join("b8:27", ":eb:12:34:56"), "mac-address"},
		{"mac dotted", "hw " + join("b827.", "eb12.", "3456"), "mac-address"},
		{"email", "contact " + join("someone", "@", "gmail", ".com"), "email-address"},
		{"windows home", join(`C:\`, `Users\`, "someone", `\repo`), "user-home-path"},
		{"windows home forward", join("c:/", "users/", "someone/repo"), "user-home-path"},
		{"msys home", join("/c", "/Users/", "someone/repo"), "user-home-path"},
		{"windows drive path", "cache " + join(`D:\`, `Projects\`, "repo"), "windows-absolute-path"},
		{"windows drive forward", "out " + join("e:/", "builds/nhm"), "windows-absolute-path"},
		{"unc path", "share " + join(`\\`, `fileserver\`, "family"), "unc-path"},
		{"linux home", "path=" + join("/ho", "me/", "someone/.config"), "user-home-path"},
		{"discord webhook", join("https://discord", ".com/api/webhooks/", "123456789012345678/", "abcDEF_123-xyz"), "discord-webhook"},
		{"private key", join("-----BEGIN ", "OPENSSH PRIVATE KEY", "-----"), "private-key"},
		{"bearer header", join("Author", "ization: Bearer ", "abcdef0123456789"), "credential-header"},
		{"cookie header", join("Coo", "kie: session=", "0123456789abcdef"), "credential-header"},
		{"lan hostname", "ssh " + join("nas.", "home.", "arpa"), "private-hostname"},
		{"mdns hostname", "open " + join("my-router", ".local"), "private-hostname"},
		{"pi serial", join("Ser", "ial\t\t: ", "10000000abcdef01"), "device-identifier"},
	}
	var s Scanner
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := rules(s.ScanContent("f.txt", []byte(tc.content)))
			if len(got) == 0 || got[0] != tc.rule {
				t.Fatalf("rules = %v, want %s", got, tc.rule)
			}
		})
	}
}

func TestScanContentAllowsApprovedAndSyntheticValues(t *testing.T) {
	allowed := []string{
		"probe 1.1.1.1, 8.8.8.8, 9.9.9.9 and 208.67.222.222.",
		"listen 127.0.0.1:8443 or 0.0.0.0; loopback ::1 and any ::",
		"documentation 192.0.2.10 198.51.100.7 203.0.113.250 2001:db8::5",
		"version 1.2.3 and go1.26.11 and oid 1.3.6.1.4.1.2021 and pkg==0.11.0.1",
		"time 12:34:56 and slice a[1:2:3]",
		"css a::before button::after and std::string",
		"mac 00:00:5e:00:53:01 and ff:ff:ff:ff:ff:ff",
		"email owner@example.com or bot@device.invalid or noreply@github.com",
		`placeholder %USERPROFILE%\repo and /home/<user> and $HOME/repo`,
		"url https://example.com/home/page and https://example.org/Users/list and http://example.net/c:/x",
		`regex [\\/]+ and escaped \\n and drive letter alone C: and a:b`,
		"webhook https://discord.com/api/webhooks/<id>/<token>",
		"Authorization: Bearer <token>",
		"dashboard https://network-health-monitor.local and network-health-monitor-2.local",
		"js window.localStorage and time.Local",
		"module github.com/LuunaVR/Network-Health-Monitor/internal/version",
	}
	var s Scanner
	for _, content := range allowed {
		if got := s.ScanContent("f.txt", []byte(content)); len(got) > 0 {
			t.Errorf("%q: unexpected findings %v", content, got)
		}
	}
}

func TestFindingsNeverContainMatchedValue(t *testing.T) {
	secret := join("10.", "20.", "30.", "40")
	var s Scanner
	for _, f := range s.ScanContent("f.txt", []byte("line one\nvps "+secret+"\n")) {
		if strings.Contains(f.String(), secret) {
			t.Fatalf("finding exposes value: %s", f)
		}
		if f.Line != 2 {
			t.Fatalf("line = %d, want 2", f.Line)
		}
	}
}

func TestPrivateTerms(t *testing.T) {
	var s Scanner
	s.AddTerm(join("Ex", "ampleOwner"))
	s.AddTerm("admin") // generic, ignored
	s.AddTerm("ab")    // too short, ignored
	s.AddPublic("github.com/exampleowner/project")

	if got := s.ScanContent("f", []byte("signed "+join("EXAMPLE", "OWNER")+" here")); len(got) != 1 || got[0].Rule != "private-term" {
		t.Fatalf("term not detected: %v", got)
	}
	for _, ok := range []string{
		"exampleownership is a different word",
		"see github.com/exampleowner/project",
		"admin user ab",
	} {
		if got := s.ScanContent("f", []byte(ok)); len(got) != 0 {
			t.Errorf("%q: unexpected findings %v", ok, got)
		}
	}
}

func TestScanPathFlagsSensitiveFiles(t *testing.T) {
	var s Scanner
	for _, name := range []string{"data/monitor.db", "certs/server.key", ".env.local", "keys/id_ed25519", "capture.pcap", "shots/photo.webp", "dist/monitor.exe", "release.tar.gz"} {
		if len(s.ScanPath(name)) == 0 {
			t.Errorf("%s: expected a finding", name)
		}
	}
	for _, name := range []string{"internal/store/db.go", "docs/images/dashboard.png", ".env.example"} {
		if got := s.ScanPath(name); len(got) != 0 {
			t.Errorf("%s: unexpected findings %v", name, got)
		}
	}
}

func TestAllowlistIsNarrow(t *testing.T) {
	s := Scanner{allow: []allowEntry{{rule: "ipv4-address", pattern: "docs/fixture.txt"}}}
	ip := join("10.", "0.", "0.", "9")
	if got := s.ScanContent("docs/fixture.txt", []byte(ip)); len(got) != 0 {
		t.Fatalf("allowlisted path still reported: %v", got)
	}
	if got := s.ScanContent("docs/other.txt", []byte(ip)); len(got) != 1 {
		t.Fatalf("allowlist leaked to another path: %v", got)
	}
	mac := join("b8:27", ":eb:00:00:01")
	if got := s.ScanContent("docs/fixture.txt", []byte(mac)); len(got) != 1 {
		t.Fatalf("allowlist leaked to another rule: %v", got)
	}
}

func pngWith(chunks ...string) []byte {
	var b bytes.Buffer
	b.Write(pngSignature)
	for _, kind := range append(chunks, "IEND") {
		data := []byte{}
		if kind != "IEND" {
			data = []byte("x")
		}
		binary.Write(&b, binary.BigEndian, uint32(len(data)))
		b.WriteString(kind)
		b.Write(data)
		binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(append([]byte(kind), data...)))
	}
	return b.Bytes()
}

func TestImageMetadata(t *testing.T) {
	var s Scanner
	if got := s.ScanFile("a.png", pngWith("IHDR", "IDAT")); len(got) != 0 {
		t.Fatalf("clean PNG reported: %v", got)
	}
	if got := rules(s.ScanFile("a.png", pngWith("IHDR", "tEXt", "IDAT"))); len(got) != 1 || got[0] != "image-metadata" {
		t.Fatalf("PNG text chunk not reported: %v", got)
	}
	if got := rules(s.ScanFile("a.png", []byte("not an image"))); len(got) != 1 || got[0] != "unreadable-image" {
		t.Fatalf("invalid PNG not reported: %v", got)
	}
	exif := []byte{0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x04, 'E', 'x', 0xFF, 0xDA}
	if got := rules(s.ScanFile("a.jpg", exif)); len(got) != 1 || got[0] != "image-metadata" {
		t.Fatalf("JPEG EXIF not reported: %v", got)
	}
	clean := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x04, 'J', 'F', 0xFF, 0xDA}
	if got := s.ScanFile("a.jpg", clean); len(got) != 0 {
		t.Fatalf("clean JPEG reported: %v", got)
	}
}
