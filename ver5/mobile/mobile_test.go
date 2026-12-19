package mobile

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"srpg/internal/cloudsave"
)

// Save times show in the phone's own zone: Go reads none on Android and would show UTC.
func TestSetZone(t *testing.T) {
	was := time.Local
	defer func() { time.Local = was }()
	time.Local = time.UTC
	setZone("Asia/Seoul")
	at := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC).Local()
	assert.Equal(t, 9, at.Hour(), "Seoul is UTC+9")
	setZone("Nowhere/Nothing")
	assert.Equal(t, "Asia/Seoul", time.Local.String(), "an unknown zone keeps the one there is")
}

func TestReportCrashUploadsOncePerProcess(t *testing.T) {
	prevSaves, prevDevice, prevGame := savesDir, bootDevice, activeGame
	prevID, prevErr := crashReportID, crashReportErr
	defer func() {
		savesDir, bootDevice, activeGame = prevSaves, prevDevice, prevGame
		crashReportOnce = sync.Once{}
		crashReportID, crashReportErr = prevID, prevErr
	}()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"id":42}`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	assert.NoError(t, cloudsave.SaveConfig(dir, cloudsave.Config{Endpoint: srv.URL}))

	savesDir = dir
	bootDevice = "TestPhone"
	activeGame = nil
	crashReportOnce = sync.Once{}
	crashReportID, crashReportErr = 0, nil

	id1, err1 := ReportCrash("panic: first")
	id2, err2 := ReportCrash("panic: second")
	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.Equal(t, int64(42), id1)
	assert.Equal(t, int64(42), id2)
	assert.Equal(t, int32(1), hits.Load(), "duplicate crash calls should upload only once")
}
