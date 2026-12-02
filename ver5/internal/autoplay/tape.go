package autoplay

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"srpg/internal/content"
	"srpg/internal/core"
)

// A tape is a played campaign kept as little as replays it: a header line with where the game began (a
// core.History without its operations) and who played it, then one line per operation done on the engine
// (core.Op). The engine is deterministic, so Replay rebuilds every state.
type TapeHeader struct {
	Tape        int // format version
	Player      string
	ContentHash string
	Difficulty  string
	Seed        uint64
	Start       *core.State `json:",omitempty"`
	DamagePct   int         `json:",omitempty"` // version 1 only: the scales set before the first command
	XPPct       int         `json:",omitempty"`
}

const tapeVersion = 2

// version 1 marked where the runner changed the engine outside its commands; version 2 keeps those as operations
const (
	markCheckpoint = "#checkpoint" // the runner kept the state to retry the battle from
	markRetry      = "#retry"      // the battle was taken again from that state, with the next random draw
	markResortie   = "#resortie"   // the battle was taken again keeping the growth (Engine.Resortie)
)

// tapeLine is a command as a tape writes it: its fields that are set.
func tapeLine(c core.Command) []byte {
	m := map[string]any{"Kind": c.Kind}
	for k, v := range map[string]string{"Actor": c.Actor, "Target": c.Target, "Skill": c.Skill, "Item": c.Item, "Trait": c.Trait, "Option": c.Option} {
		if v != "" {
			m[k] = v
		}
	}
	if c.X != 0 || c.Y != 0 {
		m["X"], m["Y"] = c.X, c.Y
	}
	if c.Count != 0 {
		m["Count"] = c.Count
	}
	if c.Deployment != nil {
		m["Deployment"] = c.Deployment
	}
	b, _ := json.Marshal(m)
	return b
}

// tapeWriter writes a tape's lines; the first error sticks and later writes do nothing.
type tapeWriter struct {
	w   io.Writer
	err error
}

func (t *tapeWriter) line(b []byte) {
	if t == nil || t.err != nil {
		return
	}
	if _, t.err = t.w.Write(append(b, '\n')); t.err != nil {
		t.err = fmt.Errorf("tape: %w", t.err)
	}
}

func (t *tapeWriter) command(c core.Command) { t.line(tapeLine(c)) }

// TapeArchive gathers the tapes of a run into one zip, a file per campaign. Tapes are added whole when their
// campaign ends; the zip is written to a temporary file next to it and moved over it on Close, so an interrupted
// run leaves the archive as it was. Tapes already in the archive are kept.
type TapeArchive struct {
	mu   sync.Mutex
	path string
	tmp  *os.File
	zw   *zip.Writer
	have map[string]bool
}

// OpenTapeArchive opens the archive at path, creating it when missing.
func OpenTapeArchive(path string) (*TapeArchive, error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return nil, err
	}
	a := &TapeArchive{path: path, tmp: tmp, zw: zip.NewWriter(tmp), have: map[string]bool{}}
	if r, err := zip.OpenReader(path); err == nil {
		defer r.Close()
		for _, f := range r.File {
			if err := a.zw.Copy(f); err != nil {
				a.abort()
				return nil, err
			}
			a.have[f.Name] = true
		}
	} else if !os.IsNotExist(err) {
		a.abort()
		return nil, err
	}
	return a, nil
}

// Add stores one tape under name, replacing nothing: a name already there gets a numbered suffix.
func (a *TapeArchive) Add(name string, tape []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := 2; a.have[name]; i++ {
		name = fmt.Sprintf("%s~%d", name, i)
	}
	w, err := a.zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
	if err != nil {
		return err
	}
	if _, err := w.Write(tape); err != nil {
		return err
	}
	a.have[name] = true
	return nil
}

// Close finishes the archive and puts it in place.
func (a *TapeArchive) Close() error {
	if err := a.zw.Close(); err != nil {
		a.abort()
		return err
	}
	if err := a.tmp.Close(); err != nil {
		os.Remove(a.tmp.Name())
		return err
	}
	if err := os.Chmod(a.tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(a.tmp.Name(), a.path)
}

func (a *TapeArchive) abort() {
	a.tmp.Close()
	os.Remove(a.tmp.Name())
}

// TapeNames lists the tapes in an archive.
func TapeNames(path string) ([]string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var out []string
	for _, f := range r.File {
		out = append(out, f.Name)
	}
	sort.Strings(out)
	return out, nil
}

// OpenTape opens one tape of an archive; name may be a unique prefix of the tape's name.
func OpenTape(path, name string) (io.ReadCloser, string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, "", err
	}
	var hit []*zip.File
	for _, f := range r.File {
		if f.Name == name {
			hit = []*zip.File{f}
			break
		}
		if len(f.Name) >= len(name) && f.Name[:len(name)] == name {
			hit = append(hit, f)
		}
	}
	if len(hit) != 1 {
		r.Close()
		return nil, "", fmt.Errorf("tape %q: %d tapes match in %s", name, len(hit), path)
	}
	rc, err := hit[0].Open()
	if err != nil {
		r.Close()
		return nil, "", err
	}
	return struct {
		io.Reader
		io.Closer
	}{rc, closers{rc, r}}, hit[0].Name, nil
}

type closers []io.Closer

func (cs closers) Close() error {
	var first error
	for _, c := range cs {
		if err := c.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// ReplayStep is one command of a replayed tape, with the engine as the command left it.
type ReplayStep struct {
	Index   int // the command's line on the tape, from 1 after the header
	Command core.Command
	Before  core.Observation // the state the command was given in
	Result  core.Result
	Engine  *core.Engine
	Mark    string // set instead of a command for an operation outside Apply (core.Op*, version 1's marks)
}

// Replay plays a tape back on d and hands every step to f. It fails when a command no longer applies, which
// happens when the rules or the data changed since the tape was made; warn is told when the content hash differs.
func Replay(d *content.Data, r io.Reader, warn func(string), f func(ReplayStep) error) (TapeHeader, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	var h TapeHeader
	if !sc.Scan() {
		return h, fmt.Errorf("tape: empty")
	}
	if err := json.Unmarshal(sc.Bytes(), &h); err != nil || h.Tape == 0 {
		return h, fmt.Errorf("tape: no header")
	}
	if h.Tape > tapeVersion {
		return h, fmt.Errorf("tape: version %d is newer than this reader (%d)", h.Tape, tapeVersion)
	}
	if h.ContentHash != d.Hash && warn != nil {
		warn(fmt.Sprintf("tape was made with other data (%.12s, now %.12s): it may stop where they differ", h.ContentHash, d.Hash))
	}
	e, err := core.NewFromHistory(d, core.History{Seed: h.Seed, Difficulty: h.Difficulty, Start: h.Start})
	if err != nil {
		return h, err
	}
	if h.Tape == 1 {
		e.SetDamagePct(h.DamagePct)
		e.SetXPPct(h.XPPct)
	}
	var checkpoint core.State
	for i := 1; sc.Scan(); i++ {
		var c core.Command
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			return h, fmt.Errorf("tape line %d: %w", i+1, err)
		}
		before := e.Observe()
		step := ReplayStep{Index: i, Command: c, Before: before}
		switch c.Kind {
		case markCheckpoint:
			checkpoint = e.Snapshot()
		case markRetry:
			checkpoint.RNG += retryDraw
			if e, err = core.Restore(d, checkpoint); err != nil {
				return h, fmt.Errorf("tape line %d: %w", i+1, err)
			}
		case markResortie:
			if err := e.Resortie(); err != nil {
				return h, fmt.Errorf("tape line %d: %w", i+1, err)
			}
		default:
			if step.Result, err = e.Do(core.Op(c)); err != nil {
				return h, fmt.Errorf("tape line %d %+v: %w", i+1, c, err)
			}
		}
		if c.Kind[0] == '#' || c.Kind[0] == '@' {
			step.Mark, step.Command = c.Kind, core.Command{}
		}
		step.Engine = e
		if err := f(step); err != nil {
			return h, err
		}
	}
	return h, sc.Err()
}

// ReplayHistory plays a game's history back on d (a save's, a feedback report's) and hands every step to f.
func ReplayHistory(d *content.Data, h core.History, f func(ReplayStep) error) error {
	e, err := core.NewFromHistory(d, h)
	if err != nil {
		return err
	}
	for i, op := range h.Ops {
		c := core.Command(op)
		step := ReplayStep{Index: i + 1, Command: c, Before: e.Observe()}
		if step.Result, err = e.Do(op); err != nil {
			return fmt.Errorf("history op %d %+v: %w", i+1, c, err)
		}
		if c.Kind[0] == '@' {
			step.Mark, step.Command = c.Kind, core.Command{}
		}
		step.Engine = e
		if err := f(step); err != nil {
			return err
		}
	}
	return nil
}

// retryDraw moves a retried battle's random draw on, so the retry plays out differently.
const retryDraw = 0x9e3779b97f4a7c15
