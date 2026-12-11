package gui

import "sync"

// Android bridge hooks wired by mobile.SetBridge on Android.
var (
	AndroidTextInput func(reqID int, title, initial string, masked bool)
	AndroidOpenURL   func(url string)

	// AndroidSetOrientation asks the Activity for "" landscape, "portrait" or "auto".
	AndroidSetOrientation func(mode string)
)

var (
	androidBridgeMu sync.Mutex
	androidNextReq  int
	androidTextCBs  = map[int]func(ok bool, text string){}
	androidOAuthCB  func(code, errMsg string)
)

// RequestAndroidTextInput opens a native Android text dialog if running on Android.
// Returns true if handled natively, false on desktop.
func RequestAndroidTextInput(title, initial string, masked bool, onDone func(ok bool, text string)) bool {
	if AndroidTextInput == nil {
		return false
	}
	androidBridgeMu.Lock()
	androidNextReq++
	id := androidNextReq
	androidTextCBs[id] = onDone
	androidBridgeMu.Unlock()
	AndroidTextInput(id, title, initial, masked)
	return true
}

// SubmitAndroidTextInput is called from Java via mobile.SubmitTextInput.
func SubmitAndroidTextInput(reqID int, ok bool, text string) {
	androidBridgeMu.Lock()
	cb := androidTextCBs[reqID]
	delete(androidTextCBs, reqID)
	androidBridgeMu.Unlock()
	if cb != nil {
		cb(ok, text)
	}
}

// SetAndroidOAuthCallback registers the callback for the next deep-link OAuth redirect.
func SetAndroidOAuthCallback(cb func(code, errMsg string)) {
	androidBridgeMu.Lock()
	androidOAuthCB = cb
	androidBridgeMu.Unlock()
}

// SubmitAndroidOAuthCode is called from Java via mobile.SubmitOAuthCode.
func SubmitAndroidOAuthCode(code, errMsg string) {
	androidBridgeMu.Lock()
	cb := androidOAuthCB
	androidOAuthCB = nil
	androidBridgeMu.Unlock()
	if cb != nil {
		cb(code, errMsg)
	}
}

// syncOrientation hands Settings.Orientation to Android when it differs from what was sent last.
func (g *Game) syncOrientation() {
	if AndroidSetOrientation == nil {
		return
	}
	if m := g.S.Settings.Orientation; g.orientSent == nil || *g.orientSent != m {
		g.orientSent = &m
		AndroidSetOrientation(m)
	}
}
