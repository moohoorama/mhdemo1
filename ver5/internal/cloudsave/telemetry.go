package cloudsave

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// BootStep records the duration of one named startup phase in milliseconds.
type BootStep struct {
	Name string `json:"name"`
	Ms   int64  `json:"ms"`
}

// BootReport is posted to /v1/telemetry/boot once the first title frame renders.
type BootReport struct {
	Platform   string     `json:"platform"`
	Device     string     `json:"device,omitempty"`
	BuildRef   string     `json:"build_ref,omitempty"`
	BuildTime  string     `json:"build_time,omitempty"`
	ColdUnpack bool       `json:"cold_unpack"`
	TotalMs    int64      `json:"total_ms"`
	Steps      []BootStep `json:"steps"`
}

// ReportBoot sends a boot timing report to the Cloudflare Worker telemetry endpoint.
func ReportBoot(ctx context.Context, endpoint string, report BootReport) error {
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	body, err := json.Marshal(report)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(endpoint, "/")+"/v1/telemetry/boot", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telemetry boot: status %d", resp.StatusCode)
	}
	return nil
}
