package cloudsave

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"srpg/internal/core"
	"srpg/internal/storage"
)

func TestShouldSyncSlot(t *testing.T) {
	cases := []struct {
		slot string
		want bool
	}{
		{"1", true},
		{"10", true},
		{"auto-scenario1", true},
		{"auto-scenario10", true},
		{"auto-battle1", false},
		{"auto-battle10", false},
		{"auto1", false},
		{"unknown", false},
	}
	for _, tc := range cases {
		if got := ShouldSyncSlot(tc.slot); got != tc.want {
			t.Errorf("ShouldSyncSlot(%q) = %v, want %v", tc.slot, got, tc.want)
		}
	}
}

func TestUploadDownloadAndSyncAll(t *testing.T) {
	var mu sync.Mutex
	objects := map[string]struct {
		data     []byte
		sha256   string
		uploaded time.Time
	}{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/v1/saves" && r.Method == http.MethodGet:
			var saves []RemoteSave
			for k, v := range objects {
				saves = append(saves, RemoteSave{
					Key:      k,
					Size:     int64(len(v.data)),
					Uploaded: v.uploaded,
					SHA256:   v.sha256,
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"saves": saves})
		case strings.HasPrefix(r.URL.Path, "/v1/saves/") && r.Method == http.MethodPut:
			key := strings.TrimPrefix(r.URL.Path, "/v1/saves/")
			b, _ := io.ReadAll(r.Body)
			sum := fmt.Sprintf("%x", sha256.Sum256(b))
			objects[key] = struct {
				data     []byte
				sha256   string
				uploaded time.Time
			}{data: b, sha256: sum, uploaded: time.Now().UTC()}
			_ = json.NewEncoder(w).Encode(map[string]any{"key": key, "size": len(b)})
		case strings.HasPrefix(r.URL.Path, "/v1/saves/") && r.Method == http.MethodGet:
			key := strings.TrimPrefix(r.URL.Path, "/v1/saves/")
			obj, ok := objects[key]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("X-Save-SHA256", obj.sha256)
			_, _ = w.Write(obj.data)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dirA := t.TempDir()
	storeA := storage.Store{Dir: dirA}
	if err := storeA.Save("1", core.State{Phase: "scenario", Revision: 7}, nil, true); err != nil {
		t.Fatal(err)
	}
	if err := storeA.Autosave(core.State{Phase: "scenario", Revision: 8}, nil); err != nil {
		t.Fatal(err)
	}
	if err := storeA.Autosave(core.State{Phase: "battle", Revision: 9}, nil); err != nil {
		t.Fatal(err)
	}

	client := NewClient(Config{Enabled: true, Endpoint: srv.URL, Token: "test-token"})
	rep, err := client.SyncAll(context.Background(), storeA)
	if err != nil {
		t.Fatalf("SyncAll upload: %v", err)
	}
	if len(rep.Uploaded) != 2 {
		t.Fatalf("expected 2 uploaded (manual + auto-scenario), got %v", rep.Uploaded)
	}
	if _, ok := objects["save-auto-battle1.json.gz"]; ok {
		t.Fatalf("auto-battle1 should never be uploaded")
	}

	// Sync into a fresh device directory B
	dirB := t.TempDir()
	storeB := storage.Store{Dir: dirB}
	repB, err := client.SyncAll(context.Background(), storeB)
	if err != nil {
		t.Fatalf("SyncAll download: %v", err)
	}
	if len(repB.Downloaded) != 2 {
		t.Fatalf("expected 2 downloaded on device B, got %v", repB.Downloaded)
	}
	st, err := storeB.Load("1")
	if err != nil || st.Revision != 7 {
		t.Fatalf("loaded slot 1 = (%+v, %v), want Revision=7", st, err)
	}
	if _, err := os.Stat(filepath.Join(dirB, "save-auto-battle1.json.gz")); !os.IsNotExist(err) {
		t.Fatalf("auto-battle1 should not exist on device B")
	}
}

func TestValidateIDAndAuth(t *testing.T) {
	for _, bad := range []string{"", "ab", "한글아이디", "user name", "a.b", "a@b", strings.Repeat("a", 33)} {
		if err := ValidateID(bad); err == nil {
			t.Errorf("ValidateID(%q) = nil, want error", bad)
		}
	}
	for _, good := range []string{"abc", "Hero_01-kr", "user_name-123"} {
		if err := ValidateID(good); err != nil {
			t.Errorf("ValidateID(%q) = %v, want nil", good, err)
		}
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/auth/register":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"token": "srpg.test.sig", "accountId": "Hero_01"})
		case "/v1/auth/login":
			_ = json.NewEncoder(w).Encode(map[string]string{"token": "srpg.test.sig", "accountId": "Hero_01"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	cfg, err := Register(context.Background(), srv.URL, "Hero_01", "pass1234")
	if err != nil || !cfg.Enabled || cfg.AccountID != "Hero_01" || cfg.Token != "srpg.test.sig" {
		t.Fatalf("Register = (%+v, %v)", cfg, err)
	}
	dir := t.TempDir()
	if err := SaveConfig(dir, cfg); err != nil {
		t.Fatal(err)
	}
	if err := Logout(dir); err != nil {
		t.Fatal(err)
	}
	got, err := LoadConfig(dir)
	if err != nil || got.Enabled || got.Token != "" || got.AccountID != "" {
		t.Fatalf("after Logout: (%+v, %v)", got, err)
	}
}
