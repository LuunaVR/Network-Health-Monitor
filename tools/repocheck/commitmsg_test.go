package main

import "testing"

func TestCheckCommitMessage(t *testing.T) {
	valid := []string{
		"feat: add discord webhook validation",
		"fix: handle vps connection failures\n",
		"ci: cache image build dependencies",
		"docs(privacy): describe scanner rules",
		"chore: release 0.1.0",
	}
	for _, msg := range valid {
		if p := checkCommitMessage(msg); len(p) != 0 {
			t.Errorf("%q: unexpected problems %v", msg, p)
		}
	}
	invalid := []string{
		"",
		"Feat: add webhook",
		"feat: add VPS pairing",
		"feat: add webhook.",
		"feat: add one two three four five six",
		"added webhook support",
		"feat:add webhook",
		"feat: add  webhook",
		"feat: add webhook \U0001F680",
		"feat!: drop legacy api",
		"feat: add webhook\n\nlonger body",
		"feat: add webhook\n\nCo-Authored-By: someone",
	}
	for _, msg := range invalid {
		if p := checkCommitMessage(msg); len(p) == 0 {
			t.Errorf("%q: expected problems", msg)
		}
	}
}

func TestCleanEditorMessage(t *testing.T) {
	raw := "fix: handle stalls\n# Please enter the commit message\n#\n# ------------------------ >8 ------------------------\ndiff --git a b\n"
	if got := cleanEditorMessage(raw); got != "fix: handle stalls" {
		t.Fatalf("got %q", got)
	}
}
