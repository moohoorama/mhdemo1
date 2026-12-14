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
	setID   *string
	setPW   *string
}

type cloudAuthState struct {
	id       string
	password string
	focus    int // 0: id, 1: password
	errMsg   string
}

func filterAccountID(s string) string {
	var b strings.Builder
	for _, ch := range s {
		if b.Len() >= 32 {
			break
		}
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			b.WriteRune(ch)
		}
	}
	return b.String()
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
	if res.setID != nil {
		g.cloudAuth.id = filterAccountID(*res.setID)
	}
	if res.setPW != nil {
		g.cloudAuth.password = *res.setPW
	}
	if res.refresh {
		g.saves.rows = g.readSlots()
	}
	if res.close && g.overlay() == "cloud_login" {
		g.closeOverlay()
	}
	if !res.ok {
		msg := res.errMsg
		if msg == "" {
			msg = res.note
		}
		if msg != "" {
			g.cloudAuth.errMsg = ""
			g.showNotice("클라우드 오류", msg)
			return
		}
	}
	if res.errMsg != "" {
		g.cloudAuth.errMsg = res.errMsg
	}
	if res.note != "" {
		if res.ok {
			g.toast(res.note, gold)
		} else {
			g.showNotice("클라우드 오류", res.note)
		}
	}
}

func (g *Game) showNotice(title, body string) {
	g.noticeTitle, g.noticeBody = title, body
	g.openOverlay("notice")
}

func (g *Game) noticeLines(maxW int) []string {
	var out []string
	for _, para := range strings.Split(g.noticeBody, "\n") {
		if strings.TrimSpace(para) == "" {
			out = append(out, "")
			continue
		}
		out = append(out, g.wrapLines(para, 16, float64(maxW))...)
	}
	return out
}

func formatCloudError(err error) string {
	if err == nil {
		return ""
	}
	raw := err.Error()
	low := strings.ToLower(raw)
	switch {
	case strings.Contains(low, "read tcp"), strings.Contains(low, "connection reset"), strings.Contains(low, "broken pipe"), strings.Contains(low, "connection abort"), strings.Contains(low, "eof"):
		return "클라우드 서버와의 연결이 끊겼습니다.\n방화벽·Wi-Fi 설정이나 네트워크 상태를 확인해 주세요.\n\n[상세]\n" + raw
	case strings.Contains(low, "dial tcp"), strings.Contains(low, "no such host"), strings.Contains(low, "network is unreachable"):
		return "클라우드 서버에 접속할 수 없습니다.\n인터넷 연결 상태를 확인해 주세요.\n\n[상세]\n" + raw
	case strings.Contains(low, "deadline exceeded"), strings.Contains(low, "timeout"):
		return "클라우드 서버 응답 시간이 초과되었습니다.\n잠시 후 다시 시도해 주세요.\n\n[상세]\n" + raw
	default:
		return raw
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
			cloudPending = &cloudSyncOutcome{note: "클라우드 동기화 실패\n" + formatCloudError(err), ok: false}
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
		g.cloudAuth.id = filterAccountID(g.cloudAuth.id + string(chars))
	} else {
		for _, ch := range chars {
			if ch >= 32 && ch != 127 && len([]rune(g.cloudAuth.password)) < 64 {
				g.cloudAuth.password += string(ch)
			}
		}
	}
}

func (g *Game) finishCloudLogin(cfg cloudsave.Config, store storage.Store, linked bool) {
	if err := cloudsave.SaveConfig(store.Dir, cfg); err != nil {
		cloudMu.Lock()
		cloudPending = &cloudSyncOutcome{errMsg: err.Error(), ok: false}
		cloudMu.Unlock()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rep, syncErr := cloudsave.NewClient(cfg).SyncAll(ctx, store)
	cloudMu.Lock()
	defer cloudMu.Unlock()
	prefix := "클라우드 연결 완료"
	if linked {
		prefix = "Google 계정 연동 완료"
	}
	if syncErr != nil {
		cloudPending = &cloudSyncOutcome{
			ok:    true,
			close: true,
			note:  fmt.Sprintf("%s (%s) · 초기 동기화 보류: %v", prefix, cfg.AccountID, syncErr),
		}
		return
	}
	cloudPending = &cloudSyncOutcome{
		refresh: true,
		ok:      true,
		close:   true,
		note:    fmt.Sprintf("%s (%s · 받음 %d, 올림 %d)", prefix, cfg.AccountID, len(rep.Downloaded), len(rep.Uploaded)),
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
			cloudPending = &cloudSyncOutcome{errMsg: formatCloudError(err), ok: false}
			cloudMu.Unlock()
			return
		}
		g.finishCloudLogin(cfg, store, false)
	}()
}

func (g *Game) startGoogleLogin(link bool) {
	if !cloudSyncing.CompareAndSwap(false, true) {
		return
	}
	g.cloudAuth.errMsg = ""
	store := g.S.Store
	var existingToken string
	if link {
		if cur, ok := g.cloudSyncConfig(); ok {
			existingToken = cur.Token
		}
	}

	if AndroidOpenURL != nil {
		verifier, challenge, err := cloudsave.NewPKCE()
		if err != nil {
			cloudSyncing.Store(false)
			g.cloudAuth.errMsg = err.Error()
			return
		}
		SetAndroidOAuthCallback(func(code, errMsg string) {
			go func() {
				defer cloudSyncing.Store(false)
				if errMsg != "" {
					cloudMu.Lock()
					cloudPending = &cloudSyncOutcome{errMsg: errMsg, note: errMsg, ok: false}
					cloudMu.Unlock()
					return
				}
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				cfg, err := cloudsave.ExchangeGoogleCode(ctx, cloudsave.DefaultEndpoint, code, verifier, cloudsave.AndroidRedirectURI, "android", existingToken, link)
				if err != nil {
					cloudMu.Lock()
					msg := formatCloudError(err)
					cloudPending = &cloudSyncOutcome{errMsg: msg, note: msg, ok: false}
					cloudMu.Unlock()
					return
				}
				g.finishCloudLogin(cfg, store, link)
			}()
		})
		authURL := cloudsave.GoogleAuthURL(cloudsave.AndroidClientID, cloudsave.AndroidRedirectURI, challenge, verifier[:16])
		AndroidOpenURL(authURL)
		return
	}

	go func() {
		defer cloudSyncing.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cfg, err := cloudsave.StartDesktopGoogleLogin(ctx, cloudsave.DefaultEndpoint, existingToken, link)
		if err != nil {
			cloudMu.Lock()
			cloudPending = &cloudSyncOutcome{errMsg: err.Error(), note: err.Error(), ok: false}
			cloudMu.Unlock()
			return
		}
		g.finishCloudLogin(cfg, store, link)
	}()
}

func (g *Game) cloudLoginWindow(dst *ebiten.Image, x, y, w, h int) {
	g.pollCloudSync()
	left := x + 32
	right := x + w - 32
	top := y + 64
	busy := cloudSyncing.Load()

	if cfg, loggedIn := g.cloudSyncConfig(); loggedIn {
		acct := cfg.AccountID
		if acct == "" {
			acct = "연결됨"
		}
		g.label(dst, "연결된 계정: "+acct, float64(left), float64(top), 20, gold)
		g.label(dst, "수동 저장과 시나리오 자동저장이 자동으로 동기화됩니다.\n(매 턴 전투 자동저장은 제외됩니다.)", float64(left), float64(top+38), 16, ink)

		syncLabel := "지금 동기화"
		var syncClick func() = g.syncCloudSaves
		var linkClick func() = func() { g.startGoogleLogin(true) }
		if busy {
			syncLabel = "동기화 중..."
			syncClick, linkClick = nil, nil
		}
		g.centeredBtn(dst, image.Rect(left, top+120, left+220, top+164), syncLabel, syncClick)
		g.centeredBtn(dst, image.Rect(right-220, top+120, right, top+164), "로그아웃", func() {
			_ = cloudsave.Logout(g.S.Store.Dir)
			g.toast("클라우드 로그아웃 완료", gold)
			g.closeOverlay()
		})
		g.centeredBtn(dst, image.Rect(left, top+182, right, top+226), "Google 계정 연동", linkClick)
		return
	}

	g.label(dst, "아이디와 비밀번호로 로그인하거나 새 계정을 만듭니다.", float64(left), float64(top), 16, ink)
	g.label(dst, "아이디는 영문, 숫자, -, _ 만 사용할 수 있습니다 (3~32자).", float64(left), float64(top+26), 14, muted)

	drawField := func(fy int, label, val string, focused bool, isID bool) {
		g.label(dst, label, float64(left), float64(fy), 15, ink)
		box := image.Rect(left, fy+24, right, fy+64)
		g.addButton(box, label, func() {
			if isID {
				g.cloudAuth.focus = 0
				RequestAndroidTextInput("아이디 (영문, 숫자, -, _)", g.cloudAuth.id, false, func(ok bool, text string) {
					if ok {
						cloudMu.Lock()
						v := text
						cloudPending = &cloudSyncOutcome{setID: &v}
						cloudMu.Unlock()
					}
				})
			} else {
				g.cloudAuth.focus = 1
				RequestAndroidTextInput("비밀번호 (4자 이상)", g.cloudAuth.password, true, func(ok bool, text string) {
					if ok {
						cloudMu.Lock()
						v := text
						cloudPending = &cloudSyncOutcome{setPW: &v}
						cloudMu.Unlock()
					}
				})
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

	drawField(top+60, "아이디", g.cloudAuth.id, g.cloudAuth.focus == 0, true)
	masked := strings.Repeat("*", len([]rune(g.cloudAuth.password)))
	drawField(top+140, "비밀번호", masked, g.cloudAuth.focus == 1, false)

	if g.cloudAuth.errMsg != "" {
		g.label(dst, wrapWidth(g.cloudAuth.errMsg, g.face(14), float64(right-left)), float64(left), float64(top+214), 14, bad)
	}

	loginLabel, regLabel, googleLabel := "로그인", "새 계정 만들기", "Google 로그인"
	var loginClick, regClick, googleClick func()
	if busy {
		loginLabel = "처리 중..."
		googleLabel = "인증 대기 중..."
	} else {
		loginClick = func() { g.submitCloudAuth(false) }
		regClick = func() { g.submitCloudAuth(true) }
		googleClick = func() { g.startGoogleLogin(false) }
	}
	g.centeredBtn(dst, image.Rect(left, top+250, left+220, top+294), loginLabel, loginClick)
	g.centeredBtn(dst, image.Rect(right-220, top+250, right, top+294), regLabel, regClick)
	g.centeredBtn(dst, image.Rect(left, top+310, right, top+354), googleLabel, googleClick)
}
