package main

import "testing"

func TestGithubIdentity(t *testing.T) {
	noreply := "@users." + "noreply.github.com"
	valid := []identity{
		{"example-login", "12345678+example-login" + noreply},
		{"Example-Login", "12345678+example-login" + noreply},
		{"example-login", "example-login" + noreply},
	}
	for _, id := range valid {
		if !githubIdentity(id) {
			t.Errorf("%s: expected accepted", id)
		}
	}
	invalid := []identity{
		{"Real Name", "12345678+example-login" + noreply},
		{"example-login", "someone@example.com"},
		{"other-login", "12345678+example-login" + noreply},
		{"example-login", "12345678+example-login" + noreply + ".example"},
		{"", ""},
	}
	for _, id := range invalid {
		if githubIdentity(id) {
			t.Errorf("%s: expected rejected", id)
		}
	}
}

func TestSigned(t *testing.T) {
	header := "tree 0123\nauthor a <a@example.com> 0 +0000\ncommitter a <a@example.com> 0 +0000\n"
	if !signed([]byte(header + "gpgsig -----BEGIN PGP SIGNATURE-----\n abc\n -----END PGP SIGNATURE-----\n\nfix: a\n")) {
		t.Error("signed commit not detected")
	}
	if signed([]byte(header + "\nfix: mention gpgsig in message\n\ngpgsig fake\n")) {
		t.Error("signature text in the message must not count")
	}
}
