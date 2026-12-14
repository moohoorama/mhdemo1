package cloudsave

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubmitBugReport(t *testing.T) {
	var gotAuth string
	var gotMeta BugReportMeta
	var gotSave []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/bug-reports", r.URL.Path)
		gotAuth = r.Header.Get("Authorization")
		require.NoError(t, r.ParseMultipartForm(4<<20))
		require.NoError(t, json.Unmarshal([]byte(r.FormValue("meta")), &gotMeta))
		if f, _, err := r.FormFile("save"); err == nil {
			defer f.Close()
			gotSave, _ = io.ReadAll(f)
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "id": 42})
	}))
	defer srv.Close()

	id, err := SubmitBugReport(context.Background(), srv.URL, "srpg.tok", BugReportMeta{
		Symptom:  "전투 중 화면이 멈춥니다",
		Platform: "desktop",
		Stage:    "B02",
		Turn:     3,
	}, []byte("fake-gzip-bytes"))
	require.NoError(t, err)
	assert.Equal(t, int64(42), id)
	assert.Equal(t, "Bearer srpg.tok", gotAuth)
	assert.Equal(t, "전투 중 화면이 멈춥니다", gotMeta.Symptom)
	assert.Equal(t, "B02", gotMeta.Stage)
	assert.Equal(t, 3, gotMeta.Turn)
	assert.Equal(t, []byte("fake-gzip-bytes"), gotSave)

	_, err = SubmitBugReport(context.Background(), srv.URL, "", BugReportMeta{Symptom: "   "}, nil)
	assert.Error(t, err)
}
