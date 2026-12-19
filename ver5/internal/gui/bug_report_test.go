package gui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"srpg/internal/cloudsave"
	"srpg/internal/session"
	"srpg/internal/storage"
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

func TestFormatCrashSymptom(t *testing.T) {
	if got := formatCrashSymptom("   "); got != "[AUTO-CRASH]\nunknown error" {
		t.Fatalf("empty errText: got %q", got)
	}
	if got := formatCrashSymptom("panic: boom"); got != "[AUTO-CRASH]\npanic: boom" {
		t.Fatalf("normal errText: got %q", got)
	}
	long := strings.Repeat("가", maxCrashSymptomRunes+200)
	got := formatCrashSymptom(long)
	if len([]rune(got)) > maxCrashSymptomRunes {
		t.Fatalf("truncated rune length = %d, want <= %d", len([]rune(got)), maxCrashSymptomRunes)
	}
	if !strings.HasSuffix(got, "\n...(truncated)") {
		t.Fatalf("expected truncated suffix, got tail %q", got[len(got)-30:])
	}
}

func TestReportCrashStartupAndRuntime(t *testing.T) {
	var gotMeta cloudsave.BugReportMeta
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/bug-reports" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := json.Unmarshal([]byte(r.FormValue("meta")), &gotMeta); err != nil {
			t.Errorf("unmarshal meta: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"id":77}`))
	}))
	defer srv.Close()

	savesDir := t.TempDir()
	if err := cloudsave.SaveConfig(savesDir, cloudsave.Config{
		Endpoint:  srv.URL,
		Enabled:   true,
		Token:     "tok-abc",
		AccountID: "acc-1",
	}); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	// Startup crash (g == nil)
	id, err := ReportCrash(context.Background(), savesDir, "android", "Pixel 9", "assetpack failed", nil)
	if err != nil {
		t.Fatalf("startup ReportCrash: %v", err)
	}
	if id != 77 {
		t.Fatalf("id = %d, want 77", id)
	}
	if gotAuth != "Bearer tok-abc" {
		t.Fatalf("auth = %q, want Bearer tok-abc", gotAuth)
	}
	if gotMeta.Platform != "android" || gotMeta.Device != "Pixel 9" || gotMeta.AccountID != "acc-1" {
		t.Fatalf("unexpected startup meta: %+v", gotMeta)
	}
	if !strings.HasPrefix(gotMeta.Symptom, "[AUTO-CRASH]\nassetpack failed") {
		t.Fatalf("unexpected startup symptom: %q", gotMeta.Symptom)
	}

	// Runtime crash (g != nil)
	g := &Game{
		platformName: "android",
		deviceName:   "Galaxy S25",
		S: &session.Session{
			Screen: "playing",
			Store:  storage.Store{Dir: savesDir},
		},
	}
	id, err = g.ReportCrash(context.Background(), "runtime error: nil pointer")
	if err != nil {
		t.Fatalf("runtime ReportCrash: %v", err)
	}
	if id != 77 || gotMeta.Screen != "playing" || gotMeta.Device != "Galaxy S25" {
		t.Fatalf("unexpected runtime meta: id=%d meta=%+v", id, gotMeta)
	}
}
