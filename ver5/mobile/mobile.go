// Package mobile is the Android binding for the desktop game's GUI.
package mobile

import (
	"path/filepath"
	"sync"
	"time"
	_ "time/tzdata" // Android has no zoneinfo where Go looks for it

	ebitenmobile "github.com/hajimehoshi/ebiten/v2/mobile"
	"srpg/internal/content"
	"srpg/internal/gui"
	"srpg/internal/session"
)

var startOnce sync.Once
var startErr error

// Start initializes one game per Android process. Assets and saves are private to the app. zone is the phone's
// time zone (Java's TimeZone ID): Go reads no TZ on Android and would show save times in UTC.
func Start(root, zone string) error {
	startOnce.Do(func() {
		setZone(zone)
		data, err := content.Load(filepath.Join(root, "runtime", "assets", "data"))
		if err != nil {
			startErr = err
			return
		}
		s, err := session.New(data, filepath.Join(root, "saves"))
		if err != nil {
			startErr = err
			return
		}
		gui.DefaultUIScale = 130 // phone screens: larger menus and windows by default
		g, err := gui.New(s, filepath.Join(root, "runtime", "assets", "fonts", "NotoSansKR.ttf"), 1, "")
		if err != nil {
			startErr = err
			return
		}
		_ = g.EnableSound() // the game plays on silent without it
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
