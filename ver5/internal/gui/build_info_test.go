package gui

import "testing"

func TestFormatBuildStamp(t *testing.T) {
	tests := []struct {
		name  string
		built string
		ref   string
		want  string
	}{
		{"both", "2026-12-07 04:15", "v1.2.3", "2026-12-07 04:15 · v1.2.3"},
		{"commit", "2026-12-07 04:15", "3c74671a", "2026-12-07 04:15 · 3c74671a"},
		{"trimmed", "  2026-12-07 04:15  ", "  v1.0  ", "2026-12-07 04:15 · v1.0"},
		{"built only", "2026-12-07 04:15", "", "2026-12-07 04:15"},
		{"ref only", "", "3c74671a", "3c74671a"},
		{"empty", "", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatBuildStamp(tc.built, tc.ref); got != tc.want {
				t.Fatalf("formatBuildStamp(%q, %q) = %q, want %q", tc.built, tc.ref, got, tc.want)
			}
		})
	}
}

func TestResolveBuildStampPreservesInjected(t *testing.T) {
	got := resolveBuildStamp("2026-12-07 04:15", "v2.0.0")
	if want := "2026-12-07 04:15 · v2.0.0"; got != want {
		t.Fatalf("resolveBuildStamp = %q, want %q", got, want)
	}
}
