package storage

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"srpg/internal/core"
	"strings"
	"time"
)

type Store struct{ Dir string }

// OnSave, if set, is called after a slot is written to disk.
var OnSave func(dir, slot string)

// SlotCount is the number of slots in each save group.
const SlotCount = 20

type SlotGroup string

const (
	Manual       SlotGroup = ""
	AutoScenario SlotGroup = "auto-scenario"
	AutoBattle   SlotGroup = "auto-battle"
	LegacyAuto   SlotGroup = "auto"
)

func (group SlotGroup) Slots() []string {
	out := make([]string, SlotCount)
	for i := range out {
		out[i] = fmt.Sprint(string(group), i+1)
	}
	return out
}

func ManualSlots() []string { return Manual.Slots() }
func AutoSlots() []string {
	return slices.Concat(AutoScenario.Slots(), AutoBattle.Slots(), LegacyAuto.Slots())
}

func IsManualSlot(slot string) bool { return slices.Contains(ManualSlots(), slot) }
func IsAutoSlot(slot string) bool   { return slices.Contains(AutoSlots(), slot) }

// AutoGroup classifies a snapshot for saving and for displaying legacy slots.
func AutoGroup(state core.State) SlotGroup {
	switch state.Phase {
	case "deployment", "battle", "result":
		return AutoBattle
	default:
		return AutoScenario
	}
}

type Settings struct {
	Replay      string `json:"replay"` // how an AI army's turn plays: "together", "spells" (a stratagem plays alone) or "one" action at a time
	Color       bool   `json:"color"`
	Detail      bool   `json:"detail"`
	TextDelayMS int    `json:"text_delay_ms"`          // the CLI's pause after each letter
	InstantText bool   `json:"instant_text,omitempty"` // the GUI shows lines whole instead of letter by letter
	AutoText    bool   `json:"auto_text,omitempty"`    // the GUI turns to the next line on its own a while after one is out
	UIScale     int    `json:"ui_scale,omitempty"`     // percent; 0 is the platform default
	Theme       string `json:"theme,omitempty"`        // UI colour theme: "" default (ink in portrait, lacquer in landscape), "ink" (수묵), "lacquer" (갈색)
	Orientation string `json:"orientation,omitempty"`  // phone screen direction: "" landscape, "portrait", "auto" follows the sensor
	DamagePct   int    `json:"damage_pct,omitempty"`   // damage dealt in percent; 0 is DefaultScalePct
	XPPct       int    `json:"xp_pct,omitempty"`       // experience gained in percent; 0 is DefaultScalePct
	CamZoneW    int    `json:"cam_zone_w,omitempty"`   // debug: width of the story scene camera's still zone in percent of the screen; 0 is DefaultCamZonePct
	CamZoneH    int    `json:"cam_zone_h,omitempty"`   // the same for its height
	// The guides, each turned off on its own: the story's way (green and side stories' yellow plates), gear
	// worth wearing or buying (yellow), shops with new stock (red), seals someone can take (sky).
	NoStoryGuide bool   `json:"no_story_guide,omitempty"`
	NoGearGuide  bool   `json:"no_gear_guide,omitempty"`
	NoNewGuide   bool   `json:"no_new_guide,omitempty"`
	NoSealGuide  bool   `json:"no_seal_guide,omitempty"`
	NoGoalGuide  bool   `json:"no_goal_guide,omitempty"` // the battle does not outline what it is won and lost by
	Sound        string `json:"sound,omitempty"`         // the GUI's sound: "" all, "sfx" effects only, "music" music only, "off"
	Speed        int    `json:"speed,omitempty"`         // the GUI's replay speed (×1, 2, 4, 8); 0 is ×1
	ExploreZoom  int    `json:"explore_zoom,omitempty"`  // the zoom the player last chose on the walk and in story scenes; 0 is the area's own
	BattleZoom   int    `json:"battle_zoom,omitempty"`   // the zoom the player last chose on a battle map; 0 is the default
	// The battle's three panels (upper left, upper right, lower right) folded while the player commands, and open while
	// others act or an event plays: both read as "the default" when unset, which is open to command and folded to watch.
	HudFolded  [3]bool `json:"hud_folded,omitempty"`
	FontText   bool    `json:"font_text,omitempty"` // debug: battle numbers and the turn banner in the brush font instead of the drawn glyphs
	HudOpen    [3]bool `json:"hud_open,omitempty"`
	TitleIntro string  `json:"title_intro,omitempty"` // selected title backdrop ID ("" = auto follow latest progress)
}

// HudFolds are the folded panels of the battle's commanding or idle (watching) state.
func (s Settings) HudFolds(idle bool) [3]bool {
	if !idle {
		return s.HudFolded
	}
	var folded [3]bool
	for i, open := range s.HudOpen {
		folded[i] = !open
	}
	return folded
}

// SetHudFolds keeps the folded panels of the battle's commanding or idle state.
func (s *Settings) SetHudFolds(idle bool, folded [3]bool) {
	if !idle {
		s.HudFolded = folded
		return
	}
	for i, f := range folded {
		s.HudOpen[i] = !f
	}
}

// ScalePcts are the percents the player may choose for the damage and experience scales.
var ScalePcts = []int{60, 70, 80, 90, 100}

// DefaultScalePct is the percent of both scales until the player chooses one.
const DefaultScalePct = 80

// DamageScale is the damage percent in force.
func (s Settings) DamageScale() int {
	if s.DamagePct == 0 {
		return DefaultScalePct
	}
	return s.DamagePct
}

// XPScale is the experience percent in force.
func (s Settings) XPScale() int {
	if s.XPPct == 0 {
		return DefaultScalePct
	}
	return s.XPPct
}

// CamZonePcts are the sizes the debug settings offer for the scene camera's still zone, in percent of the screen.
var CamZonePcts = []int{20, 35, 50, 65, 80}

// DefaultCamZonePct is the still zone's size when none is set.
const DefaultCamZonePct = 50

// CamZone is the scene camera's still zone, width and height in percent of the screen.
func (s Settings) CamZone() (int, int) {
	w, h := s.CamZoneW, s.CamZoneH
	if w == 0 {
		w = DefaultCamZonePct
	}
	if h == 0 {
		h = DefaultCamZonePct
	}
	return w, h
}

func DefaultSettings() Settings {
	return Settings{Replay: "spells", Detail: true, Speed: 1, ExploreZoom: 2, BattleZoom: 2}
}
func (s Settings) Validate() error {
	if !slices.Contains([]string{"together", "spells", "one"}, s.Replay) || s.TextDelayMS < 0 || s.TextDelayMS > 1000 || s.UIScale != 0 && (s.UIScale < 80 || s.UIScale > 180) || s.DamagePct != 0 && !slices.Contains(ScalePcts, s.DamagePct) || s.XPPct != 0 && !slices.Contains(ScalePcts, s.XPPct) || !slices.Contains([]string{"", "sfx", "music", "off"}, s.Sound) || !slices.Contains([]string{"", "portrait", "auto"}, s.Orientation) || s.CamZoneW != 0 && !slices.Contains(CamZonePcts, s.CamZoneW) || s.CamZoneH != 0 && !slices.Contains(CamZonePcts, s.CamZoneH) || s.ExploreZoom < 0 || s.ExploreZoom > 4 || s.BattleZoom < 0 || s.BattleZoom > 4 {
		return fmt.Errorf("InvalidSettings")
	}
	return nil
}
func (s Store) path(slot string) (string, error) {
	if !IsManualSlot(slot) && !IsAutoSlot(slot) {
		return "", fmt.Errorf("InvalidSlot")
	}
	return filepath.Join(s.Dir, "save-"+slot+".json.gz"), nil
}

// legacyPath is where a save of the first format lies.
func (s Store) legacyPath(slot string) string { return filepath.Join(s.Dir, "slot-"+slot+".json") }

// file is the slot's save file: the new one, or the old one when there is no new one.
func (s Store) file(slot string) (string, bool) {
	p, err := s.path(slot)
	if err != nil {
		return "", false
	}
	if _, err := os.Stat(p); err == nil {
		return p, true
	}
	if _, err := os.Stat(s.legacyPath(slot)); err == nil {
		return s.legacyPath(slot), true
	}
	return "", false
}

func (s Store) Exists(slot string) bool {
	_, ok := s.file(slot)
	return ok
}
func (s Store) Slots() []string {
	out := []string{}
	for _, id := range append(ManualSlots(), AutoSlots()...) {
		if s.Exists(id) {
			out = append(out, id)
		}
	}
	return out
}

// A save is one gzip-compressed JSON envelope, save-<slot>.json.gz: the state, a checksum of it and the game's
// history (core.History) up to the save, so a game taken up from a save still plays back from its beginning.
// Saves written before (format 1, slot-<slot>.json, plain JSON, no history) are read too; Migrate writes each again
// in the new form and leaves the old file where it was, so an older build still finds it.
type envelope struct {
	Sequence uint64          `json:"sequence,omitempty"`
	Format   int             `json:"format"`
	Checksum string          `json:"checksum"`
	State    json.RawMessage `json:"state"`
	History  *core.History   `json:"history,omitempty"`
}

const saveFormat = 2

// MarshalSaveGzip encodes state and history into the standard gzipped save envelope
// and returns the compressed bytes along with the SHA-256 hex digest of those bytes.
func MarshalSaveGzip(state core.State, h *core.History, sequence uint64) ([]byte, string, error) {
	b, err := json.Marshal(state)
	if err != nil {
		return nil, "", err
	}
	v := envelope{Sequence: sequence, Format: saveFormat, Checksum: fmt.Sprintf("%x", sha256.Sum256(b)), State: b, History: h}
	b, err = json.Marshal(v)
	if err != nil {
		return nil, "", err
	}
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	if _, err := w.Write(b); err != nil {
		return nil, "", err
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	gz := z.Bytes()
	return gz, fmt.Sprintf("%x", sha256.Sum256(gz)), nil
}

func (s Store) Save(slot string, state core.State, h *core.History, overwrite bool) error {
	return s.save(slot, state, h, overwrite, 0)
}
func (s Store) save(slot string, state core.State, h *core.History, overwrite bool, sequence uint64) error {
	p, err := s.path(slot)
	if err != nil {
		return err
	}
	if s.Exists(slot) && !overwrite {
		return fmt.Errorf("OverwriteRequired")
	}
	gz, _, err := MarshalSaveGzip(state, h, sequence)
	if err != nil {
		return err
	}
	if err := atomic(p, gz); err != nil {
		return err
	}
	if OnSave != nil {
		OnSave(s.Dir, slot)
	}
	return nil
}

// Load is the state saved in the slot.
func (s Store) Load(slot string) (core.State, error) {
	st, _, err := s.LoadGame(slot)
	return st, err
}

// LoadGame is the state saved in the slot and the history it was saved with; nil for a save made before
// histories were kept.
func (s Store) LoadGame(slot string) (core.State, *core.History, error) {
	v, err := s.envelope(slot)
	if err != nil {
		return core.State{}, nil, err
	}
	var state core.State
	err = json.Unmarshal(v.State, &state)
	return state, v.History, err
}

// envelope reads the slot's save: the new file, or the old one when there is no new one yet.
func (s Store) envelope(slot string) (envelope, error) {
	var v envelope
	p, err := s.path(slot)
	if err != nil {
		return v, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		if b, err = os.ReadFile(s.legacyPath(slot)); err != nil {
			return v, err
		}
	} else if err != nil {
		return v, err
	} else {
		r, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			return v, fmt.Errorf("CorruptSave: %w", err)
		}
		if b, err = io.ReadAll(r); err != nil {
			return v, fmt.Errorf("CorruptSave: %w", err)
		}
	}
	if err = json.Unmarshal(b, &v); err != nil {
		return v, fmt.Errorf("CorruptSave: %w", err)
	}
	if v.Format != 1 && v.Format != saveFormat {
		return v, fmt.Errorf("IncompatibleSave")
	}
	if v.Checksum != fmt.Sprintf("%x", sha256.Sum256(v.State)) {
		return v, fmt.Errorf("CorruptSave: checksum")
	}
	return v, nil
}

// Migrate writes every slot that has only an old save (slot-<slot>.json) again as a new one, checks that the new
// file reads back to the same state, and keeps the old file. It goes on past a slot it cannot move and reports
// those; a slot not moved is still read from its old file.
func (s Store) Migrate() error {
	var failed []string
	for _, slot := range append(ManualSlots(), AutoSlots()...) {
		p, _ := s.path(slot)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if _, err := os.Stat(s.legacyPath(slot)); err != nil {
			continue
		}
		if err := s.migrate(slot); err != nil {
			os.Remove(p)
			failed = append(failed, fmt.Sprintf("%s: %v", slot, err))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("migrate saves: %s", strings.Join(failed, "; "))
	}
	return nil
}

func (s Store) migrate(slot string) error {
	old, err := s.envelope(slot)
	if err != nil {
		return err
	}
	var state core.State
	if err := json.Unmarshal(old.State, &state); err != nil {
		return err
	}
	if err := s.save(slot, state, nil, true, old.Sequence); err != nil {
		return err
	}
	back, err := s.envelope(slot)
	if err != nil {
		return err
	}
	var again core.State
	if err := json.Unmarshal(back.State, &again); err != nil {
		return err
	}
	want, _ := json.Marshal(state)
	got, _ := json.Marshal(again)
	if back.Format != saveFormat || back.Sequence != old.Sequence || !bytes.Equal(want, got) {
		return fmt.Errorf("read back differs")
	}
	return nil
}

func atomic(path string, b []byte) (err error) {
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".srpg-*")
	if err != nil {
		return
	}
	defer func() { _ = f.Close(); _ = os.Remove(f.Name()) }()
	if _, err = f.Write(b); err != nil {
		return
	}
	if err = f.Sync(); err != nil {
		return
	}
	if err = f.Close(); err != nil {
		return
	}
	return os.Rename(f.Name(), path)
}
func (s Store) SaveSettings(v Settings) error {
	if err := v.Validate(); err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return atomic(filepath.Join(s.Dir, "settings.json"), b)
}
func (s Store) LoadSettings() (Settings, error) {
	v := DefaultSettings()
	b, err := os.ReadFile(filepath.Join(s.Dir, "settings.json"))
	if errors.Is(err, os.ErrNotExist) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	if err = json.Unmarshal(b, &v); err != nil {
		return DefaultSettings(), err
	}
	return v, v.Validate()
}

// SavedAt is when the slot was last written; the zero time when it is empty.
func (s Store) SavedAt(slot string) time.Time {
	p, ok := s.file(slot)
	if !ok {
		return time.Time{}
	}
	fi, err := os.Stat(p)
	if err != nil {
		return time.Time{}
	}
	return fi.ModTime()
}

// Latest is the most recently written slot, manual or automatic; false when nothing is saved.
func (s Store) Latest() (string, bool) {
	var best string
	var at time.Time
	for _, slot := range s.Slots() {
		if t := s.SavedAt(slot); best == "" || t.After(at) {
			best, at = slot, t
		}
	}
	return best, best != ""
}

// Autosave rotates through the snapshot's group and writes its sequence in the same atomic write.
func (s Store) Autosave(state core.State, h *core.History) error {
	var latest uint64
	slots := AutoGroup(state).Slots()
	for _, slot := range slots {
		if !s.Exists(slot) {
			continue
		}
		if v, err := s.envelope(slot); err == nil {
			latest = max(latest, v.Sequence)
		}
	}
	return s.save(slots[latest%uint64(len(slots))], state, h, true, latest+1)
}
