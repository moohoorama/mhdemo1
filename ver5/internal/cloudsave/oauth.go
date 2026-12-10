package cloudsave

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
)

const (
	AndroidClientID    = "532530172533-r19hgr779u97l5btu1bh9am6bums2bes.apps.googleusercontent.com"
	DesktopClientID    = "532530172533-pjt9obeddresag0b1rf08l8fmg9rht2l.apps.googleusercontent.com"
	AndroidRedirectURI = "com.orca.srpg.ver5:/oauth2callback"
)

// NewPKCE generates a random PKCE code_verifier and its S256 code_challenge.
func NewPKCE() (verifier, challenge string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

// GoogleAuthURL builds the Google OAuth 2.0 authorization URL with PKCE.
func GoogleAuthURL(clientID, redirectURI, challenge, state string) string {
	v := url.Values{
		"client_id":             {clientID},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"scope":                 {"openid email"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"state":                 {state},
	}
	return "https://accounts.google.com/o/oauth2/v2/auth?" + v.Encode()
}

// ExchangeGoogleCode exchanges a Google OAuth authorization code via the Worker backend.
// If existingToken is non-empty and link is true, the Google account is linked to that ID/PW account.
func ExchangeGoogleCode(ctx context.Context, endpoint, code, verifier, redirectURI, platform, existingToken string, link bool) (Config, error) {
	if strings.TrimSpace(endpoint) == "" {
		endpoint = DefaultEndpoint
	}
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	body, _ := json.Marshal(map[string]any{
		"code":          code,
		"code_verifier": verifier,
		"redirect_uri":  redirectURI,
		"platform":      platform,
		"link":          link,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/v1/auth/google-exchange", bytes.NewReader(body))
	if err != nil {
		return Config{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if existingToken != "" {
		req.Header.Set("Authorization", "Bearer "+existingToken)
	}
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
		return Config{}, fmt.Errorf("Google 인증 실패 (HTTP %d)", resp.StatusCode)
	}
	return Config{
		Enabled:   true,
		Endpoint:  endpoint,
		AccountID: res.AccountID,
		Token:     res.Token,
	}, nil
}

// StartDesktopGoogleLogin runs a loopback HTTP callback server, opens the system browser,
// and exchanges the authorization code via the Worker.
func StartDesktopGoogleLogin(ctx context.Context, endpoint, existingToken string, link bool) (Config, error) {
	verifier, challenge, err := NewPKCE()
	if err != nil {
		return Config{}, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return Config{}, err
	}
	defer ln.Close()
	redirectURI := fmt.Sprintf("http://%s/callback", ln.Addr().String())
	state := verifier[:16]

	type cbResult struct {
		code string
		err  error
	}
	ch := make(chan cbResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			ch <- cbResult{err: fmt.Errorf("OAuth state mismatch")}
			return
		}
		if e := r.URL.Query().Get("error"); e != "" {
			http.Error(w, "cancelled", http.StatusOK)
			ch <- cbResult{err: fmt.Errorf("Google 로그인 취소: %s", e)}
			return
		}
		code := r.URL.Query().Get("code")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body><h3>로그인이 완료되었습니다. 게임 창으로 돌아가 주세요.</h3></body></html>"))
		ch <- cbResult{code: code}
	})
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer func() { _ = srv.Shutdown(context.Background()) }()

	authURL := GoogleAuthURL(DesktopClientID, redirectURI, challenge, state)
	if err := openBrowser(authURL); err != nil {
		return Config{}, fmt.Errorf("브라우저를 열 수 없습니다: %w", err)
	}

	select {
	case <-ctx.Done():
		return Config{}, ctx.Err()
	case res := <-ch:
		if res.err != nil {
			return Config{}, res.err
		}
		return ExchangeGoogleCode(ctx, endpoint, res.code, verifier, redirectURI, "desktop", existingToken, link)
	}
}

func openBrowser(rawURL string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", rawURL).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL).Start()
	default:
		return exec.Command("xdg-open", rawURL).Start()
	}
}
