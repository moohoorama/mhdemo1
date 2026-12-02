package cli

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strings"

	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
)

// ReplayOptions sets what a replayed tape prints.
type ReplayOptions struct {
	Stage string // the stage shown command by command; empty shows one line per battle try
	Try   int    // only this try of the stage; 0 every try
	Map   bool   // the board at the start of every round of the player's army
	JSON  bool   // the shown commands as JSON lines with every unit after them, instead of text
	// Snapshot, with Stage, writes the prepared state the shown try starts from (the first try without Try) as
	// an _autoplay trace's first line, which _traituse -from and _autoplay replay -checkpoint start from.
	Snapshot string
}

// ReplayTape plays tape name of the archive at path back and prints it: a line per battle try, and the battle of
// opt.Stage in full — the sortie, every command with what came of it and the units it changed, and why it ended.
// path is a tape archive (.zip, with name), or a save (save-<slot>.json.gz) or a feedback report's history.json.
func ReplayTape(d *content.Data, path, name string, opt ReplayOptions, out io.Writer) error {
	var r io.ReadCloser
	var h *core.History
	if strings.HasSuffix(path, ".zip") {
		var full string
		var err error
		if r, full, err = autoplay.OpenTape(path, name); err != nil {
			return err
		}
		defer r.Close()
		fmt.Fprintf(out, "# %s\n", full)
	} else {
		var err error
		if h, err = readHistory(path); err != nil {
			return err
		}
		fmt.Fprintf(out, "# %s (%d ops)\n", path, len(h.Ops))
	}
	tries := map[string]int{}
	var stage string
	shown := false
	enc := json.NewEncoder(out)
	var prepared *core.State
	written := false
	step := func(s autoplay.ReplayStep) error {
		before, after := s.Before, s.Engine.Observe()
		if opt.Snapshot != "" && !written && after.Phase == "scenario" && after.Dialogue.Kind == "battle" && after.Dialogue.Stage == opt.Stage {
			st := s.Engine.Snapshot()
			prepared = &st
		}
		if s.Command.Kind == "start" && prepared != nil && !written && (opt.Try == 0 || opt.Try == tries[opt.Stage]+1) {
			b, err := json.Marshal(struct {
				Stage    string
				Try      int
				Snapshot core.State
			}{opt.Stage, tries[opt.Stage] + 1, *prepared})
			if err != nil {
				return err
			}
			if err := os.WriteFile(opt.Snapshot, append(b, '\n'), 0o644); err != nil {
				return err
			}
			written = true
		}
		if before.Phase != "battle" && after.Phase == "battle" {
			stage = after.Map.ID
			tries[stage]++
			shown = (opt.Stage == "" || opt.Stage == stage) && (opt.Try == 0 || opt.Try == tries[stage])
			if shown && opt.Stage != "" && !opt.JSON {
				fmt.Fprintf(out, "\n== %s %s 시도 %d ==\n", stage, after.Map.Name, tries[stage])
				sortieLines(d, after, out)
			}
		}
		if !shown || opt.Stage == "" {
			if before.Phase == "battle" && after.Phase == "result" && shown {
				fmt.Fprintf(out, "%-5s 시도 %-2d %s 라운드 %d%s\n", stage, tries[stage], resultWord(after.Result), after.Round, lossNote(d, after))
			}
			return nil
		}
		if opt.JSON {
			return enc.Encode(struct {
				Stage   string
				Try     int
				Command core.Command
				Round   int
				Turn    string
				Result  string
				Events  []core.Event
				Units   []core.UnitView
			}{stage, tries[stage], s.Command, after.Round, after.Turn, after.Result, s.Result.Events, after.UnitViews})
		}
		if before.Phase == "battle" && (before.Round != after.Round || before.Turn != after.Turn) && after.Phase == "battle" {
			fmt.Fprintf(out, "\n-- 라운드 %d %s 차례 --\n", after.Round, after.Turn)
			if opt.Map && after.Turn == "ally" {
				Board(d, after, out, nil)
			}
		}
		if s.Mark != "" {
			fmt.Fprintf(out, "[%s]\n", s.Mark)
			return nil
		}
		if before.Phase == "battle" && s.Command.Kind != "end" {
			fmt.Fprintf(out, "r%-2d %s\n", before.Round, commandLine(before, s.Command))
			for _, ev := range s.Result.Events {
				if l := eventLine(after, ev); l != "" {
					fmt.Fprintf(out, "      · %s\n", l)
				}
			}
			for _, l := range unitChanges(before, after) {
				fmt.Fprintf(out, "      %s\n", l)
			}
		}
		if before.Phase == "battle" && after.Phase == "result" {
			fmt.Fprintf(out, "\n=> %s 라운드 %d%s\n", resultWord(after.Result), after.Round, lossNote(d, after))
			shown = false
		}
		return nil
	}
	if h != nil {
		return autoplay.ReplayHistory(d, *h, step)
	}
	_, err := autoplay.Replay(d, r, func(w string) { fmt.Fprintln(out, "warning:", w) }, step)
	return err
}

// readHistory is the history in a save (gzip, its envelope's history) or a bare history JSON file.
func readHistory(path string) (*core.History, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if zr, err := gzip.NewReader(bytes.NewReader(b)); err == nil {
		if b, err = io.ReadAll(zr); err != nil {
			return nil, err
		}
	}
	var save struct {
		History *core.History `json:"history"`
	}
	if err := json.Unmarshal(b, &save); err == nil && save.History != nil {
		return save.History, nil
	}
	var h core.History
	if err := json.Unmarshal(b, &h); err != nil {
		return nil, err
	}
	if h.Seed == 0 && h.Start == nil && len(h.Ops) == 0 {
		return nil, fmt.Errorf("%s: no history (a save made before histories were kept?)", path)
	}
	return &h, nil
}

func resultWord(r string) string {
	if r == "victory" {
		return "승리"
	}
	return "패배"
}

// lossNote says why a lost battle ended, as autoplay counts it.
func lossNote(d *content.Data, o core.Observation) string {
	if o.Result == "victory" {
		return ""
	}
	if limit := o.Map.TurnLimit; limit > 0 && o.Round > limit {
		return " (턴 초과)"
	}
	for _, u := range o.UnitViews {
		if u.HP <= 0 && u.Faction == "ally" && d.Characters[u.Def].Lord {
			return fmt.Sprintf(" (%s 사망, %d,%d)", u.Name, u.X, u.Y)
		}
	}
	return " (목표 실패)"
}

// sortieLines lists the player's officers as the battle starts: class, level, HP, MP, traits, deputy, gear, and
// the money and items held.
func sortieLines(d *content.Data, o core.Observation, out io.Writer) {
	chars := map[string]core.Character{}
	for _, c := range o.Characters {
		chars[c.ID] = c
	}
	for _, u := range o.UnitViews {
		if u.Faction != "ally" || u.AI || u.HP <= 0 {
			continue
		}
		c := chars[u.Character]
		gear := make([]string, 0, len(c.Equipment))
		for _, slot := range slices.Sorted(keysOf(c.Equipment)) {
			gear = append(gear, d.Equipment[c.Equipment[slot]].Name)
		}
		line := fmt.Sprintf("  %s %s Lv%d (%d,%d) HP %d MP %d 특성 %s 장비 %s", u.Name, d.Classes[u.Class].Name, u.Level, u.X, u.Y,
			u.Stats.MaxHP, u.Stats.MaxMP, traitList(d, c.Learned), strings.Join(gear, "·"))
		if c.Deputy != "" {
			line += " 부관 " + d.Characters[chars[c.Deputy].Def].Name
		}
		fmt.Fprintln(out, line)
	}
	var items []string
	for _, id := range slices.Sorted(keysOf(o.Inventory)) {
		if n := o.Inventory[id]; n > 0 {
			items = append(items, fmt.Sprintf("%s %d", d.Items[id].Name, n))
		}
	}
	fmt.Fprintf(out, "  돈 %d · 소지품 %s\n", o.Money, strings.Join(items, ", "))
}

func traitList(d *content.Data, ids []string) string {
	if len(ids) == 0 {
		return "-"
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = d.Traits[id].Name
	}
	return strings.Join(names, "·")
}

func keysOf[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// who names a unit for a replay line: its name, with the troop number of a template troop.
func who(o core.Observation, id string) string {
	for _, u := range o.UnitViews {
		if u.ID == id {
			name := u.Name
			if _, n, ok := strings.Cut(id, "#"); ok {
				name += "#" + n
			}
			return name
		}
	}
	return id
}

func unitOf(o core.Observation, id string) (core.UnitView, bool) {
	for _, u := range o.UnitViews {
		if u.ID == id {
			return u, true
		}
	}
	return core.UnitView{}, false
}

// commandLine is a battle command as a replay shows it: who, from where, what.
func commandLine(o core.Observation, c core.Command) string {
	u, _ := unitOf(o, c.Actor)
	s := fmt.Sprintf("%-6s %s (%d,%d) HP %d/%d", u.Faction, who(o, c.Actor), u.X, u.Y, u.HP, u.Stats.MaxHP)
	switch c.Kind {
	case "move":
		return s + fmt.Sprintf(" 이동 → (%d,%d)", c.X, c.Y)
	case "attack":
		return s + " 공격 → " + who(o, c.Target)
	case "skill":
		return s + fmt.Sprintf(" 책략 %s → %s", c.Skill, targetText(o, c))
	case "item":
		return s + fmt.Sprintf(" 도구 %s → %s", c.Item, who(o, c.Target))
	case "wait":
		return s + " 대기"
	}
	b, _ := json.Marshal(c)
	return s + " " + string(b)
}

func targetText(o core.Observation, c core.Command) string {
	if c.Target != "" {
		return who(o, c.Target)
	}
	return fmt.Sprintf("(%d,%d)", c.X, c.Y)
}

// eventLine is what a command's event says, or "" for ones the command and unit lines already show.
func eventLine(o core.Observation, ev core.Event) string {
	switch ev.Kind {
	case "move", "wait", "end", "start":
		return ""
	}
	var parts []string
	parts = append(parts, ev.Kind)
	if ev.Actor != "" {
		parts = append(parts, who(o, ev.Actor))
	}
	if ev.Target != "" {
		parts = append(parts, "→ "+who(o, ev.Target))
	}
	if ev.Amount != 0 {
		parts = append(parts, fmt.Sprint(ev.Amount))
	}
	if ev.Text != "" {
		parts = append(parts, ev.Text)
	}
	for _, sp := range ev.Speech {
		parts = append(parts, fmt.Sprintf("「%s: %s」", sp.Actor, sp.Text))
	}
	return strings.Join(parts, " ")
}

// unitChanges lists what the command changed in the units: HP, falls, arrivals, statuses gained or lost.
func unitChanges(before, after core.Observation) []string {
	was := map[string]core.UnitView{}
	for _, u := range before.UnitViews {
		was[u.ID] = u
	}
	var out []string
	for _, u := range after.UnitViews {
		b, ok := was[u.ID]
		switch {
		case !ok || b.HP <= 0 && u.HP > 0:
			if u.HP > 0 {
				out = append(out, fmt.Sprintf("+ %s %s (%d,%d) HP %d", u.Faction, who(after, u.ID), u.X, u.Y, u.HP))
			}
			continue
		case b.HP > 0 && u.HP <= 0:
			out = append(out, fmt.Sprintf("✗ %s 쓰러짐 (%d,%d)", who(after, u.ID), u.X, u.Y))
			continue
		case b.HP != u.HP:
			out = append(out, fmt.Sprintf("%s HP %d→%d (%+d)", who(after, u.ID), b.HP, u.HP, u.HP-b.HP))
		}
		var st []string
		for _, k := range slices.Sorted(keysOf(u.Status)) {
			if u.Status[k].Turns > 0 && b.Status[k].Turns <= 0 {
				st = append(st, "+"+k)
			}
		}
		for _, k := range slices.Sorted(keysOf(b.Status)) {
			if b.Status[k].Turns > 0 && u.Status[k].Turns <= 0 {
				st = append(st, "-"+k)
			}
		}
		if len(st) > 0 {
			out = append(out, fmt.Sprintf("%s 상태 %s", who(after, u.ID), strings.Join(st, " ")))
		}
	}
	sort.Strings(out)
	return out
}
