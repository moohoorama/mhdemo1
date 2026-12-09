// Package cloudsave syncs manual and scenario-autosave slots with the Cloudflare Worker + R2 backend.
// Per-turn battle autosaves (auto-battle*) are intentionally excluded to avoid excessive sync traffic.
package cloudsave

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"srpg/internal/storage"
)

const (
	DefaultEndpoint = "https://srpg-cloudsave.moohoorama.workers.dev"
	configFileName  = "cloud.json"
	syncTimeout     = 15 * time.Second
)

// Config holds the user's cloud save endpoint and auth token in <Store.Dir>/cloud.json.
type Config struct {
	Enabled   bool   `json:"enabled"`
	Endpoint  string `json:"endpoint"`             // defaults to DefaultEndpoint
	AccountID string `json:"account_id,omitempty"` // display ID for logged-in account
	Token     string `json:"token,omitempty"`      // session token or Google OAuth ID token
	DevUser   string `json:"dev_user,omitempty"`   // optional X-Dev-User header when ALLOW_DEV_AUTH=true
}

// ValidateID checks that id consists of 3..32 ASCII letters, digits, '-' or '_'.
func ValidateID(id string) error {
	if len(id) < 3 || len(id) > 32 {
		return fmt.Errorf("아이디는 3~32자여야 합니다")
	}
	for _, r := range id {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return fmt.Errorf("아이디는 영문, 숫자, -, _만 사용할 수 있습니다")
		}
	}
	return nil
}

// Register creates a new ID/PW account on the Worker and returns a Config ready to save.
func Register(ctx context.Context, endpoint, id, password string) (Config, error) {
	return authRequest(ctx, endpoint, "/v1/auth/register", id, password)
}

// Login authenticates an existing ID/PW account on the Worker and returns a Config ready to save.
func Login(ctx context.Context, endpoint, id, password string) (Config, error) {
	return authRequest(ctx, endpoint, "/v1/auth/login", id, password)
}

// Logout clears the token and disables cloud sync in <dir>/cloud.json.
func Logout(dir string) error {
	cfg, _ := LoadConfig(dir)
	cfg.Enabled = false
	cfg.Token = ""
	cfg.AccountID = ""
	return SaveConfig(dir, cfg)
}

func authRequest(ctx context.Context, endpoint, path, id, password string) (Config, error) {
	if err := ValidateID(id); err != nil {
		return Config{}, err
	}
	if len(password) < 4 {
		return Config{}, fmt.Errorf("비밀번호는 4자 이상이어야 합니다")
	}
	if strings.TrimSpace(endpoint) == "" {
		endpoint = DefaultEndpoint
	}
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	payload, _ := json.Marshal(map[string]string{"id": id, "password": password})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+path, bytes.NewReader(payload))
	if err != nil {
		return Config{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return Config{}, err
	}
	defer resp.Body.Close()
	var res struct {
		Token     string `json:"token"`
		AccountID string `json:"accountId"`
		Error     string `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&res)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || res.Token == "" {
		if res.Error != "" {
			return Config{}, fmt.Errorf("%s", res.Error)
		}
		return Config{}, fmt.Errorf("인증 실패 (HTTP %d)", resp.StatusCode)
	}
	return Config{
		Enabled:   true,
		Endpoint:  endpoint,
		AccountID: res.AccountID,
		Token:     res.Token,
	}, nil
}

// RemoteSave describes one save object returned by GET /v1/saves.
type RemoteSave struct {
	Key      string    `json:"key"`
	Size     int64     `json:"size"`
	ETag     string    `json:"etag"`
	Uploaded time.Time `json:"uploaded"`
	SHA256   string    `json:"sha256,omitempty"`
}

// SyncReport summarizes a full bidirectional sync.
type SyncReport struct {
	Uploaded   []string
	Downloaded []string
	Skipped    []string
}

var (
	mu         sync.Mutex
	httpClient = &http.Client{Timeout: syncTimeout}
)

// ShouldSyncSlot returns true for manual slots (1..10) and scenario autosaves (auto-scenario1..10).
// Per-turn battle autosaves (auto-battle*) and legacy auto slots are excluded.
func ShouldSyncSlot(slot string) bool {
	return storage.IsManualSlot(slot) || slices.Contains(storage.AutoScenario.Slots(), slot)
}

// SaveKey returns the R2 object key name for a local slot.
func SaveKey(slot string) string {
	return "save-" + slot + ".json.gz"
}

// SlotFromKey extracts the slot name from an object key, or "" if it is not a synced save key.
func SlotFromKey(key string) string {
	if !strings.HasPrefix(key, "save-") || !strings.HasSuffix(key, ".json.gz") {
		return ""
	}
	slot := strings.TrimSuffix(strings.TrimPrefix(key, "save-"), ".json.gz")
	if !ShouldSyncSlot(slot) {
		return ""
	}
	return slot
}

// LoadConfig reads <dir>/cloud.json. Missing config returns zero Config and nil error.
func LoadConfig(dir string) (Config, error) {
	if dir == "" {
		return Config{}, nil
	}
	b, err := os.ReadFile(filepath.Join(dir, configFileName))
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, err
	}
	cfg.Endpoint = strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	return cfg, nil
}

// SaveConfig writes <dir>/cloud.json with owner-only permissions.
func SaveConfig(dir string, cfg Config) error {
	if dir == "" {
		return fmt.Errorf("cloudsave: empty store dir")
	}
	cfg.Endpoint = strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, configFileName), b, 0600)
}

// Client talks to the Cloudflare Worker R2 API.
type Client struct {
	Config Config
	HTTP   *http.Client
}

// NewClient constructs a Client from Config.
func NewClient(cfg Config) *Client {
	cfg.Endpoint = strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	return &Client{Config: cfg, HTTP: httpClient}
}

func (c *Client) enabled() bool {
	return c.Config.Enabled && c.Config.Endpoint != "" && c.Config.Token != ""
}

func (c *Client) newRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.Config.Endpoint+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Config.Token)
	if c.Config.DevUser != "" {
		req.Header.Set("X-Dev-User", c.Config.DevUser)
	}
	return req, nil
}

// List returns all remote saves for the authenticated user.
func (c *Client) List(ctx context.Context) ([]RemoteSave, error) {
	if !c.enabled() {
		return nil, fmt.Errorf("cloudsave: not configured")
	}
	req, err := c.newRequest(ctx, http.MethodGet, "/v1/saves", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cloudsave list: status %d", resp.StatusCode)
	}
	var out struct {
		Saves []RemoteSave `json:"saves"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Saves, nil
}

// UploadSlot uploads save-<slot>.json.gz if ShouldSyncSlot(slot) is true.
func (c *Client) UploadSlot(ctx context.Context, dir, slot string) error {
	if !c.enabled() || !ShouldSyncSlot(slot) {
		return nil
	}
	key := SaveKey(slot)
	data, err := os.ReadFile(filepath.Join(dir, key))
	if err != nil {
		return err
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	req, err := c.newRequest(ctx, http.MethodPut, "/v1/saves/"+url.PathEscape(key), bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("X-Save-SHA256", sum)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("cloudsave upload %s: status %d", key, resp.StatusCode)
	}
	return nil
}

// DownloadSlot downloads save-<slot>.json.gz into dir atomically.
func (c *Client) DownloadSlot(ctx context.Context, dir, slot string) error {
	if !c.enabled() || !ShouldSyncSlot(slot) {
		return nil
	}
	key := SaveKey(slot)
	req, err := c.newRequest(ctx, http.MethodGet, "/v1/saves/"+url.PathEscape(key), nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("cloudsave download %s: status %d", key, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	if want := resp.Header.Get("X-Save-SHA256"); want != "" {
		got := fmt.Sprintf("%x", sha256.Sum256(data))
		if got != want {
			return fmt.Errorf("cloudsave download %s: sha256 mismatch", key)
		}
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".cloud-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = tmp.Close(); _ = os.Remove(tmpName) }()
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, filepath.Join(dir, key))
}

// SyncAll synchronizes Manual and AutoScenario slots between local store and R2.
// Newer timestamp wins; identical SHA-256 blobs are skipped. AutoBattle slots are never synced.
func (c *Client) SyncAll(ctx context.Context, store storage.Store) (SyncReport, error) {
	var rep SyncReport
	if !c.enabled() {
		return rep, fmt.Errorf("cloudsave: not configured")
	}
	remoteList, err := c.List(ctx)
	if err != nil {
		return rep, err
	}
	remoteBySlot := make(map[string]RemoteSave, len(remoteList))
	for _, r := range remoteList {
		if slot := SlotFromKey(r.Key); slot != "" {
			remoteBySlot[slot] = r
		}
	}

	candidates := slices.Concat(storage.ManualSlots(), storage.AutoScenario.Slots())
	for _, slot := range candidates {
		localPath := filepath.Join(store.Dir, SaveKey(slot))
		fi, localErr := os.Stat(localPath)
		localExists := localErr == nil
		remote, remoteExists := remoteBySlot[slot]

		switch {
		case !localExists && !remoteExists:
			continue
		case !localExists && remoteExists:
			if err := c.DownloadSlot(ctx, store.Dir, slot); err != nil {
				return rep, err
			}
			rep.Downloaded = append(rep.Downloaded, slot)
		case localExists && !remoteExists:
			if err := c.UploadSlot(ctx, store.Dir, slot); err != nil {
				return rep, err
			}
			rep.Uploaded = append(rep.Uploaded, slot)
		default:
			if remote.SHA256 != "" {
				if b, err := os.ReadFile(localPath); err == nil {
					if fmt.Sprintf("%x", sha256.Sum256(b)) == remote.SHA256 {
						rep.Skipped = append(rep.Skipped, slot)
						continue
					}
				}
			}
			if remote.Uploaded.After(fi.ModTime().Add(2 * time.Second)) {
				if err := c.DownloadSlot(ctx, store.Dir, slot); err != nil {
					return rep, err
				}
				rep.Downloaded = append(rep.Downloaded, slot)
			} else if fi.ModTime().After(remote.Uploaded.Add(2 * time.Second)) {
				if err := c.UploadSlot(ctx, store.Dir, slot); err != nil {
					return rep, err
				}
				rep.Uploaded = append(rep.Uploaded, slot)
			} else {
				rep.Skipped = append(rep.Skipped, slot)
			}
		}
	}
	return rep, nil
}

// SyncSlotAsync uploads a single synced slot in the background when cloud.json is enabled.
// It is a no-op for per-turn battle autosaves (auto-battle*) and when cloud save is disabled.
func SyncSlotAsync(dir, slot string) {
	if !ShouldSyncSlot(slot) {
		return
	}
	cfg, err := LoadConfig(dir)
	if err != nil || !cfg.Enabled || cfg.Endpoint == "" || cfg.Token == "" {
		return
	}
	go func() {
		mu.Lock()
		defer mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), syncTimeout)
		defer cancel()
		_ = NewClient(cfg).UploadSlot(ctx, dir, slot)
	}()
}
