package cloudsave

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// BugReportMeta carries the player's symptom description and runtime context
// uploaded alongside a gzipped save snapshot to /v1/bug-reports.
type BugReportMeta struct {
	Symptom    string `json:"symptom"`
	AccountID  string `json:"account_id,omitempty"`
	Platform   string `json:"platform,omitempty"`
	Device     string `json:"device,omitempty"`
	BuildRef   string `json:"build_ref,omitempty"`
	BuildTime  string `json:"build_time,omitempty"`
	Screen     string `json:"screen,omitempty"`
	Phase      string `json:"phase,omitempty"`
	Stage      string `json:"stage,omitempty"`
	Node       string `json:"node,omitempty"`
	Turn       int    `json:"turn,omitempty"`
	SaveSHA256 string `json:"save_sha256,omitempty"`
}

// SubmitBugReport uploads a bug report (symptom + metadata + optional gzipped save)
// to the Cloudflare Worker endpoint and returns the created report ID.
// Authentication is optional: if bearerToken is non-empty, it is attached as a Bearer header.
func SubmitBugReport(ctx context.Context, endpoint, bearerToken string, meta BugReportMeta, saveGzip []byte) (int64, error) {
	if strings.TrimSpace(meta.Symptom) == "" {
		return 0, fmt.Errorf("증상을 입력해 주세요")
	}
	if strings.TrimSpace(endpoint) == "" {
		endpoint = DefaultEndpoint
	}
	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")

	metaBytes, err := json.Marshal(meta)
	if err != nil {
		return 0, err
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if err := mw.WriteField("meta", string(metaBytes)); err != nil {
		return 0, err
	}
	if len(saveGzip) > 0 {
		fw, err := mw.CreateFormFile("save", "save.json.gz")
		if err != nil {
			return 0, err
		}
		if _, err := fw.Write(saveGzip); err != nil {
			return 0, err
		}
	}
	if err := mw.Close(); err != nil {
		return 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/v1/bug-reports", &body)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if strings.TrimSpace(bearerToken) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(bearerToken))
	}

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var res struct {
		OK    bool   `json:"ok"`
		ID    int64  `json:"id"`
		Error string `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&res)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !res.OK {
		if res.Error != "" {
			return 0, fmt.Errorf("버그 리포트 전송 실패: %s", res.Error)
		}
		return 0, fmt.Errorf("버그 리포트 전송 실패 (status %d)", resp.StatusCode)
	}
	return res.ID, nil
}
