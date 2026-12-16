package gui

import (
	"testing"

	"srpg/internal/session"
)

func TestBugReportAndroidInputSkipsEbitenTextInput(t *testing.T) {
	prev := AndroidTextInput
	defer func() { AndroidTextInput = prev }()

	AndroidTextInput = func(reqID int, title, initial string, masked bool) {}

	g := &Game{S: &session.Session{}}
	g.openBugReport()
	if g.overlay() != "bug_report" {
		t.Fatalf("expected bug_report overlay, got %q", g.overlay())
	}

	// On Android, bugReportInput should skip exp/textinput.Composer.Update() and leave the overlay open.
	g.bugReportInput()
	if g.overlay() != "bug_report" {
		t.Fatalf("expected bug_report overlay to stay open, got %q", g.overlay())
	}

	// Android back button (backPressed) should close the overlay via Escape.
	prevBack := backPressed
	backPressed = true
	defer func() { backPressed = prevBack }()
	g.bugReportInput()
	if g.overlay() != "" {
		t.Fatalf("expected bug_report overlay to close on back, got %q", g.overlay())
	}
}
