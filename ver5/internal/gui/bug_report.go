package gui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/cloudsave"
	"srpg/internal/storage"
)

type bugReportState struct {
	entry   *textEntry
	errMsg  string
	focused bool
}

type bugReportOutcome struct {
	setText *string
	done    bool
	id      int64
	errMsg  string
}

var (
	bugReportSending atomic.Bool
	bugReportMu      sync.Mutex
	bugReportPending *bugReportOutcome
)

func (g *Game) bugReportSlot() *cornerSlot {
	if g.recap != nil {
		return nil
	}
	return &cornerSlot{label: "버그 제보", click: g.openBugReport}
}

func (g *Game) openBugReport() {
	g.bugReport = bugReportState{
		entry:   newTextEntry("", true),
		focused: true,
	}
	g.openOverlay("bug_report")
}

func (g *Game) pollBugReport() {
	bugReportMu.Lock()
	res := bugReportPending
	bugReportPending = nil
	bugReportMu.Unlock()
	if res == nil {
		return
	}
	if res.setText != nil && g.bugReport.entry != nil {
		g.bugReport.entry = newTextEntry(*res.setText, true)
		g.bugReport.errMsg = ""
	}
	if !res.done {
		return
	}
	if res.errMsg != "" {
		g.showNotice("버그 리포트 오류", res.errMsg)
		return
	}
	if g.overlay() == "bug_report" {
		g.closeOverlay()
	}
	g.toast(fmt.Sprintf("버그 리포트가 전송되었습니다 (#%d)", res.id), gold)
}

func (g *Game) bugReportInput() {
	if g.bugReport.entry == nil {
		g.bugReport.entry = newTextEntry("", true)
	}
	if bugReportSending.Load() {
		return
	}
	if AndroidTextInput != nil {
		// On Android, text input goes through the native EditText dialog (RequestAndroidTextInput).
		// Running exp/textinput.Composer.Update() every frame would force-open Ebitengine's IME on
		// EbitenView, prevent dismissing the soft keyboard, and drop Hangul syllables.
		if keyJustPressed(ebiten.KeyEscape) {
			g.closeOverlay()
		}
		return
	}
	done, cancel := g.bugReport.entry.update()
	if cancel {
		g.closeOverlay()
		return
	}
	if done {
		g.bugReport.entry.insert("\n")
	}
}

func (g *Game) submitBugReport() {
	if bugReportSending.Load() {
		return
	}
	if g.bugReport.entry == nil {
		g.bugReport.entry = newTextEntry("", true)
	}
	symptom := strings.TrimSpace(g.bugReport.entry.finish())
	if symptom == "" {
		g.bugReport.errMsg = "증상을 입력해 주세요."
		return
	}
	g.bugReport.errMsg = ""

	if !bugReportSending.CompareAndSwap(false, true) {
		return
	}

	endpoint, bearer, meta, saveGzip := g.buildBugReport(symptom)

	go func() {
		defer bugReportSending.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		id, err := cloudsave.SubmitBugReport(ctx, endpoint, bearer, meta, saveGzip)
		bugReportMu.Lock()
		if err != nil {
			bugReportPending = &bugReportOutcome{done: true, errMsg: formatCloudError(err)}
		} else {
			bugReportPending = &bugReportOutcome{done: true, id: id}
		}
		bugReportMu.Unlock()
	}()
}

const maxCrashSymptomRunes = 6000

func formatCrashSymptom(errText string) string {
	s := strings.TrimSpace(errText)
	if s == "" {
		s = "unknown error"
	}
	if !strings.HasPrefix(s, "[AUTO-CRASH]") {
		s = "[AUTO-CRASH]\n" + s
	}
	runes := []rune(s)
	if len(runes) > maxCrashSymptomRunes {
		const suffix = "\n...(truncated)"
		s = string(runes[:maxCrashSymptomRunes-len([]rune(suffix))]) + suffix
	}
	return s
}

func (g *Game) buildBugReport(symptom string) (endpoint, bearer string, meta cloudsave.BugReportMeta, saveGzip []byte) {
	platform := ""
	device := ""
	savesDir := ""
	if g != nil {
		platform = g.platformName
		device = g.deviceName
		if g.S != nil {
			meta.Screen = g.S.Screen
			savesDir = g.S.Store.Dir
		}
	}
	if platform == "" {
		if AndroidTextInput != nil {
			platform = "android"
		} else {
			platform = runtime.GOOS
		}
	}
	meta.Symptom = symptom
	meta.Platform = platform
	meta.Device = device
	meta.BuildRef = BuildRef
	meta.BuildTime = BuildTime

	endpoint = cloudsave.DefaultEndpoint
	if savesDir != "" {
		if cfg, err := cloudsave.LoadConfig(savesDir); err == nil {
			if cfg.Endpoint != "" {
				endpoint = cfg.Endpoint
			}
			if cfg.Enabled && cfg.Token != "" {
				bearer = cfg.Token
				meta.AccountID = cfg.AccountID
			}
		}
	}

	if g != nil && g.S != nil && g.S.Engine != nil {
		func() {
			defer func() { _ = recover() }()
			o := g.S.View()
			meta.Phase = o.Phase
			if g.S.Data != nil && o.Stage >= 0 && o.Stage < len(g.S.Data.Stages) {
				meta.Stage = g.S.Data.Stages[o.Stage].ID
			}
			meta.Node = o.Node
			meta.Turn = o.Round
			if gz, sha, err := storage.MarshalSaveGzip(g.S.Engine.Snapshot(), g.S.Engine.History(), 0); err == nil {
				saveGzip = gz
				meta.SaveSHA256 = sha
			}
		}()
	}
	return endpoint, bearer, meta, saveGzip
}

// ReportCrash uploads an unhandled crash/error report along with the current save snapshot (when available).
func (g *Game) ReportCrash(ctx context.Context, errText string) (int64, error) {
	return ReportCrash(ctx, "", "", "", errText, g)
}

// ReportCrash uploads an unhandled crash/error report to /v1/bug-reports.
// g may be nil when the crash happens during startup before the Game instance is created.
func ReportCrash(ctx context.Context, savesDir, platform, device, errText string, g *Game) (int64, error) {
	symptom := formatCrashSymptom(errText)
	endpoint, bearer, meta, saveGzip := g.buildBugReport(symptom)
	if platform != "" {
		meta.Platform = platform
	}
	if meta.Device == "" && device != "" {
		meta.Device = device
	}
	if g == nil && savesDir != "" {
		if cfg, err := cloudsave.LoadConfig(savesDir); err == nil {
			if cfg.Endpoint != "" {
				endpoint = cfg.Endpoint
			}
			if cfg.Enabled && cfg.Token != "" {
				bearer = cfg.Token
				meta.AccountID = cfg.AccountID
			}
		}
	}
	return cloudsave.SubmitBugReport(ctx, endpoint, bearer, meta, saveGzip)
}

func (g *Game) bugReportWindow(dst *ebiten.Image, x, y, w, h int) {
	if g.bugReport.entry == nil {
		g.bugReport.entry = newTextEntry("", true)
	}
	left := x + 28
	right := x + w - 28
	top := y + 54
	sending := bugReportSending.Load()

	prompt := wrapWidth("버그 리포팅 하시려면, 아래 칸에 증상을 적어주세요.", g.face(16), float64(right-left))
	g.label(dst, prompt, float64(left), float64(top), 16, ink)
	promptLines := strings.Count(prompt, "\n") + 1
	boxTop := top + promptLines*24 + 12
	boxBottom := y + h - 88
	box := image.Rect(left, boxTop, right, boxBottom)

	g.addButton(box, "버그 증상 입력", func() {
		if sending {
			return
		}
		g.bugReport.focused = true
		RequestAndroidTextInput("버그 증상을 적어주세요", g.bugReport.entry.text, false, func(ok bool, text string) {
			if ok {
				bugReportMu.Lock()
				v := text
				bugReportPending = &bugReportOutcome{setText: &v}
				bugReportMu.Unlock()
			}
		})
	})

	fill := color.NRGBA{R: 26, G: 24, B: 22, A: 245}
	rim := goldDim
	if g.bugReport.focused {
		rim = gold
		fill = color.NRGBA{R: 34, G: 31, B: 28, A: 250}
	}
	rect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), fill)
	strokeRect(dst, float32(box.Min.X)+.5, float32(box.Min.Y)+.5, float32(box.Dx())-1, float32(box.Dy())-1, 1.5, rim)

	if g.bugReport.entry.text == "" && g.bugReport.entry.comp == "" {
		g.label(dst, "증상을 입력해 주세요...", float64(box.Min.X+10), float64(box.Min.Y+8), 16, muted)
	}
	g.drawEntry(dst, g.bugReport.entry, box, 16)

	if g.bugReport.errMsg != "" {
		g.label(dst, g.bugReport.errMsg, float64(left), float64(boxBottom+6), 14, bad)
	}

	btnY0, btnY1 := y+h-56, y+h-18
	gap := 16
	btnW := min(180, (right-left-gap)/2)
	cx := x + w/2
	okLabel := "확인"
	var okClick func() = g.submitBugReport
	var cancelClick func() = g.closeOverlay
	if sending {
		okLabel = "전송 중..."
		okClick = nil
		cancelClick = nil
	}
	g.centeredBtn(dst, image.Rect(cx-gap/2-btnW, btnY0, cx-gap/2, btnY1), okLabel, okClick)
	g.centeredBtn(dst, image.Rect(cx+gap/2, btnY0, cx+gap/2+btnW, btnY1), "취소", cancelClick)
}
