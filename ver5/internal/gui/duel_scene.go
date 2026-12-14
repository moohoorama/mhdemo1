package gui

import (
	"fmt"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/duelview"

	"srpg/internal/content"
	"srpg/internal/core"
)

// startDuelScene stages a battle in the map editor's trial mode where the stage's duel
// triggers, and begins replaying it. It does not touch the campaign save.
func (g *Game) startDuelScene(stage int, duel content.Duel, enemyAttacks bool) error {
	g.editor = &mapEditor{level: 1, facing: "NW", selected: -1, zoom: 1, brushSize: 4}
	g.editorOpen(stage)
	g.editorTrial()
	if g.editorReturn == nil {
		return fmt.Errorf("trial failed: %s", g.editor.message)
	}
	e := g.S.Engine
	if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
		return err
	}
	plan, err := e.DeploymentPlan()
	if err != nil {
		return err
	}
	for _, cmd := range plan {
		if _, err := e.Apply(cmd); err != nil {
			return err
		}
	}
	if !g.S.Data.Characters[duel.Ally].Playable {
		snap := e.Snapshot()
		for i := range snap.Units {
			if snap.Units[i].Faction == "enemy" && !slices.Contains(e.Observe().Map.VictoryTargets(), snap.Units[i].ID) {
				snap.Units[i].HP = 0
			}
		}
		e, err = core.Restore(g.S.Data, snap)
		if err != nil {
			return err
		}
		g.S.Engine = e
		if _, err = e.Apply(core.Command{Kind: "wait", Actor: g.S.Data.Campaign.Deployment[0]}); err != nil {
			return err
		}
	}
	snap := e.Snapshot()
	ai, ei := -1, -1
	for i, u := range snap.Units {
		if u.Character == duel.Ally {
			ai = i
		}
		if u.Character == duel.Enemy {
			ei = i
		}
	}
	if ai < 0 || ei < 0 {
		return fmt.Errorf("missing duel participants %s", duel.ID)
	}
	st := g.S.Data.Stages[stage]
	placed := false
	if snap.Units[ei].Policy == "hold" {
		snap.Units[ai].X, snap.Units[ai].Y = snap.Units[ei].X-1, snap.Units[ei].Y
		placed = true
	}
	if snap.Units[ai].AI {
		snap.Turn = "support"
	}
	for y := 1; y < st.Height-1 && !placed; y++ {
		for x := 1; x < st.Width-2 && !placed; x++ {
			free := true
			for i, u := range snap.Units {
				if i != ai && i != ei && u.HP > 0 && u.Y == y && (u.X == x || u.X == x+1) {
					free = false
				}
			}
			if free {
				snap.Units[ai].X = x
				snap.Units[ai].Y = y
				snap.Units[ei].X = x + 1
				snap.Units[ei].Y = y
				placed = true
			}
		}
	}
	if !placed {
		return fmt.Errorf("no adjacent cells")
	}
	if enemyAttacks {
		snap.Turn = "enemy"
	}
	g.S.Engine, err = core.Restore(openDuel(g.S.Data, stage, duel.ID), snap)
	if err != nil {
		return err
	}
	e = g.S.Engine
	before := e.Observe()
	g.ensureField(before)
	cmd := core.Command{Kind: "attack", Actor: snap.Units[ai].ID, Target: snap.Units[ei].ID}
	if enemyAttacks {
		cmd.Actor, cmd.Target = cmd.Target, cmd.Actor
	}
	r, err := e.Apply(cmd)
	if err != nil {
		return err
	}
	found := false
	for _, event := range r.Events {
		if event.Kind == "duel" {
			found = event.DuelID == duel.ID && event.Outcome == duel.Outcome
		}
	}
	if !found {
		return fmt.Errorf("attack did not trigger %s", duel.ID)
	}
	g.replayOne(before, cmd, r.Events)
	g.player.Update(stagger)
	for i := 0; i < 300 && g.player.Duel == nil && g.player.Busy(); i++ {
		g.player.Update(.1)
	}
	if g.player.Duel == nil {
		return fmt.Errorf("duel screen did not start")
	}
	g.modals = nil
	if g.player.Duel.Fighters[0].Name != g.name(duel.Ally) {
		return fmt.Errorf("participants reversed")
	}
	return nil
}

// PreviewDuelTransition replays the battle-to-duel transition of a stage duel in a loop,
// without touching the campaign.
func (g *Game) PreviewDuelTransition(id string) error {
	for stage, st := range g.S.Data.Stages {
		for _, d := range st.Duels {
			if d.ID == id {
				g.previewRate = 1
				g.duelPreview = func() error { return g.startDuelScene(stage, d, false) }
				return g.duelPreview()
			}
		}
	}
	return fmt.Errorf("unknown duel %q", id)
}

var previewRates = []float64{1, .25, .1, .03}

// updateDuelPreviewKeys: P pauses, 1-4 pick the speed (1, 1/4, 1/10, 1/33), Left/Right step
// a frame (Shift: ten), R restarts the scene.
func (g *Game) updateDuelPreviewKeys() {
	if keyJustPressed(ebiten.KeyP) {
		g.previewPaused = !g.previewPaused
	}
	for i, key := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
		if keyJustPressed(key) {
			g.previewRate = previewRates[i]
		}
	}
	if v := g.player.Duel; v != nil {
		step := 0.0
		if keyJustPressed(ebiten.KeyRight) {
			step = 1.0 / 60
		}
		if keyJustPressed(ebiten.KeyLeft) {
			step = -1.0 / 60
		}
		if ebiten.IsKeyPressed(ebiten.KeyShift) {
			step *= 10
		}
		if step != 0 {
			g.previewPaused = true
			v.Advance(step)
		}
	}
	t := &duelview.Transition
	for _, k := range []struct {
		down, up ebiten.Key
		v        *float64
		step     float64 // added; or multiplied when mul
		mul      bool
	}{
		{ebiten.KeyQ, ebiten.KeyW, &t.ZoomFactor, 1.25, true},
		{ebiten.KeyA, ebiten.KeyS, &t.PanTime, .1, false},
		{ebiten.KeyZ, ebiten.KeyX, &t.ZoomTime, .1, false},
		{ebiten.KeyT, ebiten.KeyG, &t.UITime, .1, false},
		{ebiten.KeyE, ebiten.KeyD, &t.StartScale, 1.25, true},
	} {
		for i, key := range []ebiten.Key{k.down, k.up} {
			if !keyJustPressed(key) {
				continue
			}
			sign := float64(2*i - 1)
			switch {
			case k.mul && sign > 0:
				*k.v *= k.step
			case k.mul:
				*k.v /= k.step
			default:
				*k.v = max(.1, *k.v+sign*k.step)
			}
			g.restartDuelPreview()
		}
	}
	if keyJustPressed(ebiten.KeyR) {
		g.restartDuelPreview()
	}
}

func (g *Game) restartDuelPreview() {
	g.previewIdle = 1 << 20
	g.player.Skip()
}

func (g *Game) drawDuelPreviewInfo(dst *ebiten.Image) {
	v := g.player.Duel
	if g.duelPreview == nil || v == nil {
		return
	}
	state := fmt.Sprintf("%.0f%%", g.previewRate*100)
	if g.previewPaused {
		state = "정지"
	}
	pan, zoom, ui := v.Phase()
	t := duelview.Transition
	g.outlined(dst, fmt.Sprintf("%.2f/%.2fs  스크롤 %.2f 확대 %.2f UI %.2f  배속 %s   [P]정지 [1-4]속도 [←→]프레임 [R]다시 [Enter]건너뛰기", v.Clock, v.Length(), pan, zoom, ui, state), 12, float64(uiH-58), 15)
	g.outlined(dst, fmt.Sprintf("전투확대 %.2f [Q/W]  스크롤 %.2fs [A/S]  확대 %.2fs [Z/X]  일기토UI %.2fs [T/G]  시작크기 %.3f [E/D]", t.ZoomFactor, t.PanTime, t.ZoomTime, t.UITime, t.StartScale), 12, float64(uiH-34), 15)
}

func (g *Game) updateDuelPreview() {
	g.updateDuelPreviewKeys()
	if g.player.Duel != nil || g.player.Busy() {
		g.previewIdle = 0
		return
	}
	if g.previewIdle++; g.previewIdle < 90 {
		return
	}
	g.previewIdle = 0
	g.endEditorTrial()
	if err := g.duelPreview(); err != nil {
		g.duelPreview = nil
		g.toast(err.Error(), bad)
	}
}

// openDuel is the data with the stage duel's conditions dropped, so the scene can stage it whatever has happened.
func openDuel(d *content.Data, stage int, id string) *content.Data {
	dd := *d
	dd.Stages = slices.Clone(d.Stages)
	dd.Stages[stage].Duels = slices.Clone(d.Stages[stage].Duels)
	for i := range dd.Stages[stage].Duels {
		if dd.Stages[stage].Duels[i].ID == id {
			dd.Stages[stage].Duels[i].If = nil
		}
	}
	return &dd
}
