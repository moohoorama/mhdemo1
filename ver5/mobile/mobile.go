// Package mobile is the Android binding for the desktop game's GUI.
package mobile

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"
	_ "time/tzdata" // Android has no zoneinfo where Go looks for it

	ebitenmobile "github.com/hajimehoshi/ebiten/v2/mobile"
	"srpg/internal/assetpack"
	"srpg/internal/content"
	"srpg/internal/gui"
	"srpg/internal/session"
)

var startOnce sync.Once
var startErr error
var bootDevice string
var bootUnpackMs int64
var bootColdUnpack bool
var apkPackPath string
var apkPackOffset int64
var apkPackLength int64
var bootTracker *gui.BootTracker
var savesDir string
var activeGame *gui.Game
var crashReportOnce sync.Once
var crashReportID int64
var crashReportErr error

// BootProgress receives human-readable loading stage labels on Android while StartWithProgress runs.
type BootProgress interface {
	OnStep(label string)
}

// SetBootInfo records device metadata and Android-side asset unpack timing before StartWithProgress.
func SetBootInfo(device string, unpackMs int64, coldUnpack bool) {
	bootDevice = device
	bootUnpackMs = unpackMs
	bootColdUnpack = coldUnpack
}

// SetAPKPack configures direct pread access to an uncompressed assets.dat stored inside the APK file.
func SetAPKPack(apkPath string, offset, length int64) {
	apkPackPath = apkPath
	apkPackOffset = offset
	apkPackLength = length
}

// MarkViewAttached marks when EbitenView is attached so first-frame render time is measured separately.
func MarkViewAttached() {
	if bootTracker != nil {
		bootTracker.Step("first_frame", "")
	}
}

// Start initializes one game per Android process.
func Start(root, zone string) error {
	return StartWithProgress(root, zone, nil)
}

// StartWithProgress initializes one game per Android process, reporting each loading step to cb
// and sending the full boot timeline to the cloud telemetry endpoint on the first rendered frame.
func StartWithProgress(root, zone string, cb BootProgress) error {
	startOnce.Do(func() {
		var onStep func(string)
		if cb != nil {
			onStep = cb.OnStep
		}
		bt := gui.NewBootTracker("android", bootDevice, onStep)
		bt.RecordPreStep("unpack_assets", bootUnpackMs, bootColdUnpack)
		bootTracker = bt

		setZone(zone)
		savesDir = filepath.Join(root, "saves")
		assetsDir := filepath.Join(root, "runtime", "assets")
		if apkPackPath != "" && apkPackLength > 0 {
			bt.Step("pack_mount", "에셋 팩 여는 중…")
			if _, err := assetpack.MountAt(apkPackPath, apkPackOffset, apkPackLength, assetsDir); err != nil {
				startErr = err
				return
			}
		} else {
			packPath := filepath.Join(assetsDir, "assets.dat")
			if _, err := os.Stat(packPath); err == nil {
				bt.Step("pack_mount", "에셋 팩 여는 중…")
				if _, err := assetpack.Mount(packPath, assetsDir); err != nil {
					startErr = err
					return
				}
			}
		}
		bt.Step("content_load", "게임 데이터 불러오는 중…")
		data, err := content.Load(filepath.Join(assetsDir, "data"))
		if err != nil {
			startErr = err
			return
		}
		bt.Step("session_new", "저장 데이터 준비 중…")
		s, err := session.New(data, filepath.Join(root, "saves"))
		if err != nil {
			startErr = err
			return
		}
		gui.DefaultUIScale = 160 // phone screens: larger menus, text, and windows by default
		g, err := gui.NewWithProgress(s, filepath.Join(assetsDir, "fonts", "NotoSansKR.ttf"), 1, "", bt.Step)
		if err != nil {
			startErr = err
			return
		}
		g.EnableSoundAsync()
		activeGame = g
		bt.Step("ebiten_attach", "화면 준비 중…")
		g.SetBootTracker(bt)
		ebitenmobile.SetGame(g)
	})
	return startErr
}

// setZone makes zone (an IANA ID such as "Asia/Seoul") the local time zone; an unknown one leaves it as it is.
func setZone(zone string) {
	if loc, err := time.LoadLocation(zone); err == nil {
		time.Local = loc
	}
}

// Back queues Escape on the game thread instead of mutating GUI state from Java.
func Back() { gui.RequestBack() }

// PlatformBridge lets MainActivity provide native text input and browser launch on Android.
type PlatformBridge interface {
	OpenTextInput(reqID int, title, initial string, masked bool)
	OpenURL(url string)
	SetOrientation(mode string) // "", "portrait", "auto"
}

// SetBridge wires Android Activity helpers into the GUI.
func SetBridge(b PlatformBridge) {
	if b == nil {
		gui.AndroidTextInput = nil
		gui.AndroidOpenURL = nil
		gui.AndroidSetOrientation = nil
		return
	}
	gui.AndroidTextInput = b.OpenTextInput
	gui.AndroidOpenURL = b.OpenURL
	gui.AndroidSetOrientation = b.SetOrientation
}

// SetSafeArea reports the display cutout and gesture insets in device pixels; Java's UI thread calls it.
func SetSafeArea(l, t, r, b int) { gui.SetSafeArea(l, t, r, b) }

// SubmitTextInput delivers the result of a native Android EditText dialog back to Go.
func SubmitTextInput(reqID int, ok bool, text string) {
	gui.SubmitAndroidTextInput(reqID, ok, text)
}

// SubmitOAuthCode delivers the Google OAuth authorization code from an Android deep link.
func SubmitOAuthCode(code, errMsg string) {
	gui.SubmitAndroidOAuthCode(code, errMsg)
}

// ReportCrash uploads a fatal startup or runtime error to /v1/bug-reports once per process.
func ReportCrash(errText string) (int64, error) {
	crashReportOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		crashReportID, crashReportErr = gui.ReportCrash(ctx, savesDir, "android", bootDevice, errText, activeGame)
	})
	return crashReportID, crashReportErr
}
