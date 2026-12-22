package gui

import (
	"image/color"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// BuildTime and BuildRef are injected at link time by release/package builds:
//
//	-ldflags "-X 'srpg/internal/gui.BuildTime=2026-12-07 04:15' -X 'srpg/internal/gui.BuildRef=v1.0.0'"
//
// When empty (such as plain `go run` or `go build`), buildStamp falls back to the
// executable's modification time and the current git tag (or short commit hash).
var (
	BuildTime string
	BuildRef  string
)

var (
	buildStampOnce sync.Once
	buildStampText string
)

// buildStamp returns the formatted build timestamp and git tag/commit shown on the title screen.
func buildStamp() string {
	buildStampOnce.Do(func() {
		buildStampText = resolveBuildStamp(BuildTime, BuildRef)
	})
	return buildStampText
}

// drawBuildStamp renders the build timestamp and git tag/commit in the bottom-right corner of the title screen.
func (g *Game) drawBuildStamp(dst *ebiten.Image) {
	stamp := buildStamp()
	if stamp == "" {
		return
	}
	const size = 14
	tw := g.width(stamp, size)
	right := float64(uiW) - 20
	bottom := float64(uiH) - 12
	if !safe.Empty() {
		right = min(right, float64(safe.Max.X)-16)
		bottom = min(bottom, float64(safe.Max.Y)-10)
	}
	x := right - tw
	y := bottom - size*1.45
	col := color.NRGBA{R: muted.R, G: muted.G, B: muted.B, A: 220}
	if g.perf.enabled {
		col = color.NRGBA{R: gold.R, G: gold.G, B: gold.B, A: 235}
		rect(dst, float32(x-10), float32(y+size*0.55), 5, 5, col)
	}
	g.label(dst, stamp, x+1, y+1, size, color.NRGBA{A: 180})
	g.label(dst, stamp, x, y, size, col)

	if g.perf.holdT > 0.08 && !g.perf.fired {
		frac := float32(min(1, g.perf.holdT/buildStampHoldSeconds))
		barY := float32(bottom + 2)
		rect(dst, float32(x), barY, float32(tw), 3, color.NRGBA{R: 30, G: 24, B: 18, A: 200})
		rect(dst, float32(x), barY, float32(tw)*frac, 3, gold)
	}
}

func resolveBuildStamp(built, ref string) string {
	built = strings.TrimSpace(built)
	ref = strings.TrimSpace(ref)
	if built == "" {
		built = executableModTime()
	}
	if ref == "" {
		ref = fallbackGitRef()
	}
	return formatBuildStamp(built, ref)
}

func formatBuildStamp(built, ref string) string {
	built = strings.TrimSpace(built)
	ref = strings.TrimSpace(ref)
	switch {
	case built != "" && ref != "":
		return built + " · " + ref
	case built != "":
		return built
	default:
		return ref
	}
}

func executableModTime() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return info.ModTime().Local().Format("2006-01-02 15:04")
}

func fallbackGitRef() string {
	if runtime.GOOS != "android" && runtime.GOOS != "ios" {
		if tag := gitOutput("describe", "--tags", "--exact-match", "HEAD"); tag != "" {
			return tag
		}
	}
	if rev := vcsRevision(); rev != "" {
		return rev
	}
	if runtime.GOOS != "android" && runtime.GOOS != "ios" {
		if rev := gitOutput("rev-parse", "--short", "HEAD"); rev != "" {
			return rev
		}
	}
	return ""
}

func vcsRevision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && s.Value != "" {
			if len(s.Value) > 8 {
				return s.Value[:8]
			}
			return s.Value
		}
	}
	return ""
}

func gitOutput(args ...string) string {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
