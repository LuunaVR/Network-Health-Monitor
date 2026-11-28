package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// maxScanBytes bounds memory use. Larger files fail closed until reviewed.
const maxScanBytes = 16 << 20

var sensitiveExtensions = map[string]bool{
	".db": true, ".sqlite": true, ".sqlite3": true, ".db-wal": true, ".db-shm": true,
	".pem": true, ".key": true, ".p12": true, ".pfx": true, ".jks": true, ".keystore": true,
	".kdbx": true, ".ovpn": true, ".pcap": true, ".pcapng": true, ".har": true, ".log": true,
	".img": true, ".iso": true,
}

var sensitiveNames = map[string]bool{
	"id_rsa": true, "id_dsa": true, "id_ecdsa": true, "id_ed25519": true,
	".netrc": true, ".pypirc": true, ".npmrc": true, ".git-credentials": true,
	"known_hosts": true, "authorized_keys": true, "credentials": true,
	".privacy-terms.local": true,
}

// opaqueExtensions are binaries and archives whose contents cannot be
// reviewed in a diff. Build outputs and downloads belong in ignored folders.
var opaqueExtensions = map[string]bool{
	".exe": true, ".dll": true, ".so": true, ".dylib": true, ".a": true, ".o": true,
	".bin": true, ".zip": true, ".tar": true, ".gz": true, ".tgz": true, ".xz": true,
	".zst": true, ".7z": true, ".rar": true, ".jar": true, ".whl": true, ".deb": true,
	".rpm": true, ".msi": true, ".dmg": true, ".pyc": true, ".class": true,
}

// uncheckedImages are formats whose metadata this tool cannot inspect.
var uncheckedImages = map[string]bool{
	".gif": true, ".webp": true, ".tif": true, ".tiff": true, ".heic": true,
	".heif": true, ".bmp": true, ".avif": true, ".psd": true,
}

// ScanPath applies filename rules and content rules to the path itself.
func (s *Scanner) ScanPath(name string) []Finding {
	base := strings.ToLower(path.Base(name))
	ext := path.Ext(base)
	var out []Finding
	add := func(rule string) {
		if !s.allowed(rule, name) {
			out = append(out, Finding{Path: name, Rule: rule})
		}
	}
	if sensitiveExtensions[ext] || sensitiveNames[base] || isEnvFile(base) {
		add("sensitive-filename")
	}
	if uncheckedImages[ext] {
		add("unchecked-image-format")
	}
	if opaqueExtensions[ext] {
		add("unreviewable-artifact")
	}
	for _, f := range s.ScanContent(name, []byte(name)) {
		f.Line = 0
		out = append(out, f)
	}
	return out
}

// isEnvFile matches dotenv files other than committed templates.
func isEnvFile(base string) bool {
	switch base {
	case ".env":
		return true
	case ".env.example", ".env.sample", ".env.template":
		return false
	}
	return strings.HasPrefix(base, ".env.")
}

// ScanFile applies every rule to one file's content.
func (s *Scanner) ScanFile(name string, data []byte) []Finding {
	out := s.ScanContent(name, data)
	ext := strings.ToLower(path.Ext(name))
	var meta bool
	var err error
	switch ext {
	case ".png":
		meta, err = pngHasMetadata(data)
	case ".jpg", ".jpeg":
		meta, err = jpegHasMetadata(data)
	}
	switch {
	case err != nil && !s.allowed("unreadable-image", name):
		out = append(out, Finding{Path: name, Rule: "unreadable-image"})
	case meta && !s.allowed("image-metadata", name):
		out = append(out, Finding{Path: name, Rule: "image-metadata"})
	}
	return out
}

// ScanDir scans every file below root, reporting paths relative to root.
func (s *Scanner) ScanDir(root string) ([]Finding, int, error) {
	var out []Finding
	files := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		files++
		out = append(out, s.ScanPath(rel)...)
		if !d.Type().IsRegular() {
			if !s.allowed("special-file", rel) {
				out = append(out, Finding{Path: rel, Rule: "special-file"})
			}
			return nil
		}
		data, tooLarge, err := readBounded(p)
		if err != nil {
			return err
		}
		if tooLarge {
			if !s.allowed("file-too-large", rel) {
				out = append(out, Finding{Path: rel, Rule: "file-too-large"})
			}
			return nil
		}
		out = append(out, s.ScanFile(rel, data)...)
		return nil
	})
	return out, files, err
}

func readBounded(p string) (data []byte, tooLarge bool, err error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	data, err = io.ReadAll(io.LimitReader(f, maxScanBytes+1))
	if err != nil {
		return nil, false, err
	}
	return data, len(data) > maxScanBytes, nil
}

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

// pngHasMetadata reports text, EXIF or timestamp chunks.
func pngHasMetadata(data []byte) (bool, error) {
	if !bytes.HasPrefix(data, pngSignature) {
		return false, fmt.Errorf("not a PNG file")
	}
	for i := len(pngSignature); i+8 <= len(data); {
		length := int(binary.BigEndian.Uint32(data[i:]))
		kind := string(data[i+4 : i+8])
		switch kind {
		case "tEXt", "zTXt", "iTXt", "eXIf", "tIME":
			return true, nil
		case "IEND":
			return false, nil
		}
		next := i + 12 + length
		if length < 0 || next > len(data) {
			return false, fmt.Errorf("truncated PNG chunk")
		}
		i = next
	}
	return false, fmt.Errorf("PNG without end chunk")
}

// jpegHasMetadata reports EXIF, XMP, IPTC and comment segments.
func jpegHasMetadata(data []byte) (bool, error) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return false, fmt.Errorf("not a JPEG file")
	}
	for i := 2; i+2 <= len(data); {
		if data[i] != 0xFF {
			return false, fmt.Errorf("invalid JPEG marker")
		}
		marker := data[i+1]
		if marker == 0xDA || marker == 0xD9 { // image data or end of image
			return false, nil
		}
		if marker == 0xE1 || marker == 0xED || marker == 0xFE {
			return true, nil
		}
		if i+4 > len(data) {
			break
		}
		length := int(binary.BigEndian.Uint16(data[i+2:]))
		if length < 2 {
			return false, fmt.Errorf("invalid JPEG segment")
		}
		i += 2 + length
	}
	return false, fmt.Errorf("truncated JPEG file")
}

func runPrivacy(dir string, out io.Writer) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	s, err := newScanner(root)
	if err != nil {
		return err
	}
	findings, files, err := s.ScanDir(dir)
	if err != nil {
		return err
	}
	if files == 0 {
		return fmt.Errorf("no files found to scan in snapshot")
	}
	if err := report(out, findings, "privacy scan"); err != nil {
		return err
	}
	fmt.Fprintf(out, "privacy scan: %d file(s), no findings\n", files)
	return nil
}
