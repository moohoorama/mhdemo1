package gui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/cloudsave"
	"srpg/internal/storage"
)

func init() {
	storage.OnSave = cloudsave.SyncSlotAsync
}

var (
	cloudSyncing atomic.Bool
	cloudMu      sync.Mutex
	cloudPending *cloudSyncOutcome
)

type cloudSyncOutcome struct {
	note    string
	errMsg  string
	ok      bool
	refresh bool
	close   bool
}

type cloudAuthState struct {
	id       string
	password string
	focus    int // 0: id, 1: password
	errMsg   string
}

func (g *Game) cloudSyncConfig() (cloudsave.Config, bool) {
	cfg, err := cloudsave.LoadConfig(g.S.Store.Dir)
	ok := err == nil && cfg.Enabled && cfg.Endpoint != "" && cfg.Token != ""
	return cfg, ok
}

func (g *Game) cloudSyncConfigured() bool {
	_, ok := g.cloudSyncConfig()
	return ok
}

func (g *Game) pollCloudSync() {
	cloudMu.Lock()
	res := cloudPending
	cloudPending = nil
	cloudMu.Unlock()
	if res == nil {
		return
	}
	if res.refresh {
		g.saves.rows = g.readSlots()
	}
	if res.errMsg != "" {
		g.cloudAuth.errMsg = res.errMsg
	}
	if res.close && g.overlay() == "cloud_login" {
		g.closeOverlay()
	}
	if res.note != "" {
		if res.ok {
			g.toast(res.note, gold)
		} else {
			g.toast(res.note, bad)
		}
	}
}

func (g *Game) syncCloudSaves() {
	if !cloudSyncing.CompareAndSwap(false, true) {
		return
	}
	cfg, ok := g.cloudSyncConfig()
	if !ok {
		cloudSyncing.Store(false)
		return
	}
	store := g.S.Store
	go func() {
		defer cloudSyncing.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		rep, err := cloudsave.NewClient(cfg).SyncAll(ctx, store)
		cloudMu.Lock()
		defer cloudMu.Unlock()
		if err != nil {
			cloudPending = &cloudSyncOutcome{note: fmt.Sprintf("클라우드 동기화 실패: %v", err), ok: false}
			return
		}
		cloudPending = &cloudSyncOutcome{
			refresh: true,
			ok:      true,
			note:    fmt.Sprintf("클라우드 동기화 완료 (받음 %d, 올림 %d)", len(rep.Downloaded), len(rep.Uploaded)),
		}
	}()
}

// drawTitleCloudButton draws a distinct celadon-indigo button above "이어하기" on the title screen.
func (g *Game) drawTitleCloudButton(dst *ebiten.Image, r image.Rectangle) {
	cfg, loggedIn := g.cloudSyncConfig()
	label := "클라우드 저장"
	if loggedIn && cfg.AccountID != "" {
		label = "클라우드 · " + cfg.AccountID
	} else if loggedIn {
		label = "클라우드 · 연결됨"
	}

	click := func() {
		if loggedIn {
			g.openCloudLogin()
			return
		}
		g.askWith(
			"저장 데이터 동기화를 위해 인증하시겠습니까?\n게임 플레이 외의 어떤 정보도 전송하지 않습니다.",
			"예", "아니오",
			g.openCloudLogin,
		)
	}

	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	body := color.NRGBA{R: 24, G: 44, B: 60, A: 242}
	rim := color.NRGBA{R: 112, G: 176, B: 204, A: 255}
	fg := color.NRGBA{R: 222, G: 240, B: 248, A: 255}
	g.addButton(r, label, click)
	if hovered(r) {
		body = color.NRGBA{R: 34, G: 62, B: 84, A: 248}
		rim = color.NRGBA{R: 164, G: 222, B: 246, A: 255}
	}
	rect(dst, x, y, w, h, body)
	strokeRect(dst, x+.5, y+.5, w-1, h-1, 1.5, rim)
	strokeRect(dst, x+3.5, y+3.5, w-7, h-7, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 26})

	dotCol := color.NRGBA{R: 138, G: 156, B: 166, A: 220}
	if loggedIn {
		dotCol = color.NRGBA{R: 116, G: 226, B: 178, A: 255}
	}
	rect(dst, x+14, y+h/2-4, 8, 8, dotCol)
	g.label(dst, label, float64(r.Min.X)+30, btnTextY(r, 20), 20, fg)
}

func (g *Game) openCloudLogin() {
	g.cloudAuth = cloudAuthState{}
	g.openOverlay("cloud_login")
}

func (g *Game) cloudLoginInput() {
	if keyJustPressed(ebiten.KeyTab) {
		g.cloudAuth.focus = 1 - g.cloudAuth.focus
		return
	}
	if keyJustPressed(ebiten.KeyEnter) {
		if !g.cloudSyncConfigured() && !cloudSyncing.Load() {
			g.submitCloudAuth(false)
		}
		return
	}
	if keyJustPressed(ebiten.KeyBackspace) {
		if g.cloudAuth.focus == 0 {
			if n := len(g.cloudAuth.id); n > 0 {
				g.cloudAuth.id = g.cloudAuth.id[:n-1]
			}
		} else {
			if r := []rune(g.cloudAuth.password); len(r) > 0 {
				g.cloudAuth.password = string(r[:len(r)-1])
			}
		}
		return
	}
	chars := ebiten.AppendInputChars(nil)
	if len(chars) == 0 {
		return
	}
	if g.cloudAuth.focus == 0 {
		for _, ch := range chars {
			if len(g.cloudAuth.id) >= 32 {
				break
			}
			if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
				g.cloudAuth.id += string(ch)
			}
		}
	} else {
		for _, ch := range chars {
			if ch >= 32 && ch != 127 && len([]rune(g.cloudAuth.password)) < 64 {
				g.cloudAuth.password += string(ch)
			}
		}
	}
}

func (g *Game) submitCloudAuth(register bool) {
	if !cloudSyncing.CompareAndSwap(false, true) {
		return
	}
	id := strings.TrimSpace(g.cloudAuth.id)
	pw := g.cloudAuth.password
	g.cloudAuth.errMsg = ""
	store := g.S.Store
	go func() {
		defer cloudSyncing.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var (
			cfg cloudsave.Config
			err error
		)
		if register {
			cfg, err = cloudsave.Register(ctx, cloudsave.DefaultEndpoint, id, pw)
		} else {
			cfg, err = cloudsave.Login(ctx, cloudsave.DefaultEndpoint, id, pw)
		}
		if err != nil {
			cloudMu.Lock()
			cloudPending = &cloudSyncOutcome{errMsg: err.Error(), ok: false}
			cloudMu.Unlock()
			return
		}
		if err := cloudsave.SaveConfig(store.Dir, cfg); err != nil {
			cloudMu.Lock()
			cloudPending = &cloudSyncOutcome{errMsg: err.Error(), ok: false}
			cloudMu.Unlock()
			return
		}
		rep, syncErr := cloudsave.NewClient(cfg).SyncAll(ctx, store)
		cloudMu.Lock()
		defer cloudMu.Unlock()
		if syncErr != nil {
			cloudPending = &cloudSyncOutcome{
				ok:    true,
				close: true,
				note:  fmt.Sprintf("로그인 완료 (%s) · 초기 동기화 보류: %v", cfg.AccountID, syncErr),
			}
			return
		}
		cloudPending = &cloudSyncOutcome{
			refresh: true,
			ok:      true,
			close:   true,
			note:    fmt.Sprintf("클라우드 연결 완료 (%s · 받음 %d, 올림 %d)", cfg.AccountID, len(rep.Downloaded), len(rep.Uploaded)),
		}
	}()
}

func (g *Game) cloudLoginWindow(dst *ebiten.Image, x, y, w, h int) {
	g.pollCloudSync()
	left := x + 32
	right := x + w - 32
	top := y + 64

	if cfg, loggedIn := g.cloudSyncConfig(); loggedIn {
		acct := cfg.AccountID
		if acct == "" {
			acct = "연결됨"
		}
		g.label(dst, "연결된 계정: "+acct, float64(left), float64(top), 20, gold)
		g.label(dst, "수동 저장과 시나리오 자동저장이 자동으로 동기화됩니다.\n(매 턴 전투 자동저장은 제외됩니다.)", float64(left), float64(top+38), 16, ink)

		syncLabel := "지금 동기화"
		var syncClick func() = g.syncCloudSaves
		if cloudSyncing.Load() {
			syncLabel = "동기화 중..."
			syncClick = nil
		}
		g.centeredBtn(dst, image.Rect(left, top+120, left+220, top+164), syncLabel, syncClick)
		g.centeredBtn(dst, image.Rect(right-220, top+120, right, top+164), "로그아웃", func() {
			_ = cloudsave.Logout(g.S.Store.Dir)
			g.toast("클라우드 로그아웃 완료", gold)
			g.closeOverlay()
		})
		return
	}

	g.label(dst, "아이디와 비밀번호로 로그인하거나 새 계정을 만듭니다.", float64(left), float64(top), 16, ink)
	g.label(dst, "아이디는 영문, 숫자, -, _ 만 사용할 수 있습니다 (3~32자).", float64(left), float64(top+26), 14, muted)

	drawField := func(fy int, label, val string, focused bool) {
		g.label(dst, label, float64(left), float64(fy), 15, ink)
		box := image.Rect(left, fy+24, right, fy+64)
		g.addButton(box, label, func() {
			if label == "아이디" {
				g.cloudAuth.focus = 0
			} else {
				g.cloudAuth.focus = 1
			}
		})
		fill := color.NRGBA{R: 26, G: 24, B: 22, A: 245}
		rim := goldDim
		if focused {
			rim = gold
			fill = color.NRGBA{R: 34, G: 31, B: 28, A: 250}
		}
		rect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), fill)
		strokeRect(dst, float32(box.Min.X)+.5, float32(box.Min.Y)+.5, float32(box.Dx())-1, float32(box.Dy())-1, 1.5, rim)
		shown := val
		if focused {
			shown += "_"
		}
		g.label(dst, shown, float64(box.Min.X+12), btnTextY(box, 18), 18, ink)
	}

	drawField(top+60, "아이디", g.cloudAuth.id, g.cloudAuth.focus == 0)
	masked := strings.Repeat("*", len([]rune(g.cloudAuth.password)))
	drawField(top+140, "비밀번호", masked, g.cloudAuth.focus == 1)

	if g.cloudAuth.errMsg != "" {
		g.label(dst, g.cloudAuth.errMsg, float64(left), float64(top+218), 14, bad)
	}

	busy := cloudSyncing.Load()
	loginLabel, regLabel := "로그인", "새 계정 만들기"
	var loginClick, regClick func()
	if busy {
		loginLabel = "처리 중..."
	} else {
		loginClick = func() { g.submitCloudAuth(false) }
		regClick = func() { g.submitCloudAuth(true) }
	}
	g.centeredBtn(dst, image.Rect(left, top+254, left+220, top+298), loginLabel, loginClick)
	g.centeredBtn(dst, image.Rect(right-220, top+254, right, top+298), regLabel, regClick)
}
