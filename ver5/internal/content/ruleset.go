package content

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"srpg/internal/assetpack"
)

const (
	RuleSetLegacy = "legacy"
	RuleSetReform = "reform"
)

// NormalizeRuleSet returns "reform" for "reform" and "" (legacy) otherwise.
func NormalizeRuleSet(s string) string {
	if s == RuleSetReform {
		return RuleSetReform
	}
	return ""
}

// HasReform reports whether a reform dataset is available alongside the base data.
func (d *Data) HasReform() bool {
	return d != nil && (d.RuleSet == RuleSetReform || d.reformDir != "" || d.reformPackKey != "")
}

// ForRuleSet returns d for legacy (""/"legacy") or a cached overlay loaded from assets/data_reform
// (or gob/data_reform.gob in the mounted assetpack) for "reform". The base legacy Data is never mutated.
func (d *Data) ForRuleSet(ruleSet string) (*Data, error) {
	rs := NormalizeRuleSet(ruleSet)
	if rs == "" || d.RuleSet == rs {
		return d, nil
	}
	if d.reformCache != nil {
		return d.reformCache, nil
	}
	if d.reformPackKey != "" {
		if b, ok, err := assetpack.ReadRel(d.reformPackKey); ok {
			if err != nil {
				return nil, err
			}
			c, err := DecodeGobBytes(b)
			if err != nil {
				return nil, err
			}
			c.RuleSet = RuleSetReform
			c.baseDir = d.baseDir
			c.reformPackKey = d.reformPackKey
			d.reformCache = c
			return c, nil
		}
	}
	if d.reformDir == "" {
		return nil, fmt.Errorf("reform dataset not found")
	}

	// Shallow copy base and deep-clone the maps that data_reform may modify or replace.
	c := *d
	c.RuleSet = RuleSetReform
	c.difficulty = ""
	c.random = RandomOptions{}
	c.reformCache = nil
	c.Classes = maps.Clone(d.Classes)
	c.Characters = maps.Clone(d.Characters)
	c.Equipment = maps.Clone(d.Equipment)
	c.Items = maps.Clone(d.Items)
	c.Skills = maps.Clone(d.Skills)
	c.Traits = maps.Clone(d.Traits)
	c.Shops = maps.Clone(d.Shops)

	var files []string
	err := filepath.WalkDir(d.reformDir, func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() && strings.HasSuffix(p, ".json") {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	// Allow data_reform files to replace whole maps cleanly via an overlay envelope or standard Data sections.
	type reformOverlay struct {
		ReplaceTraits    bool `json:"ReplaceTraits,omitempty"`
		ReplaceSkills    bool `json:"ReplaceSkills,omitempty"`
		ReplaceClasses   bool `json:"ReplaceClasses,omitempty"`
		ReplaceEquipment bool `json:"ReplaceEquipment,omitempty"`
		ReplaceItems     bool `json:"ReplaceItems,omitempty"`
	}

	h := sha256.New()
	h.Write([]byte(d.Hash))
	h.Write([]byte("|reform|"))
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		h.Write([]byte(filepath.ToSlash(p[len(d.reformDir):])))
		h.Write(b)
		var ov reformOverlay
		_ = json.Unmarshal(b, &ov)
		if ov.ReplaceTraits {
			c.Traits = map[string]Trait{}
		}
		if ov.ReplaceSkills {
			c.Skills = map[string]Skill{}
		}
		if ov.ReplaceClasses {
			c.Classes = map[string]Class{}
		}
		if ov.ReplaceEquipment {
			c.Equipment = map[string]Equipment{}
		}
		if ov.ReplaceItems {
			c.Items = map[string]Item{}
		}
		// Strip overlay flags before strictDecode into Data.
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(b, &raw); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		delete(raw, "ReplaceTraits")
		delete(raw, "ReplaceSkills")
		delete(raw, "ReplaceClasses")
		delete(raw, "ReplaceEquipment")
		delete(raw, "ReplaceItems")
		clean, err := json.Marshal(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		if err := strictDecode(clean, &c); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
	}

	c.Hash = fmt.Sprintf("%x", h.Sum(nil))
	c.link()
	if err := c.linkDifficulties(); err != nil {
		return nil, err
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("reform data validate: %w", err)
	}
	d.reformCache = &c
	return &c, nil
}

// TraitGroup returns the enhancement group key of trait id (t.Group when set, else id).
func (d *Data) TraitGroup(id string) string {
	if t, ok := d.Traits[id]; ok && t.Group != "" {
		return t.Group
	}
	return id
}

// TraitStage returns the enhancement stage of trait id (0 for single-tier traits, 1..3 for tiered traits).
func (d *Data) TraitStage(id string) int {
	return d.Traits[id].Stage
}

// TraitFamily returns all trait IDs sharing id's enhancement Group, ordered by Stage ascending.
// For single-tier traits (Group == ""), it returns []string{id}.
func (d *Data) TraitFamily(id string) []string {
	t, ok := d.Traits[id]
	if !ok {
		return nil
	}
	if t.Group == "" {
		return []string{id}
	}
	var out []string
	for k, tr := range d.Traits {
		if tr.Group == t.Group {
			out = append(out, k)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		si, sj := d.Traits[out[i]].Stage, d.Traits[out[j]].Stage
		if si != sj {
			return si < sj
		}
		return out[i] < out[j]
	})
	return out
}

// TraitHighest deduplicates ids by enhancement Group, keeping only the highest Stage in each group.
// Traits without a Group are kept as-is (deduplicated by id).
func (d *Data) TraitHighest(ids []string) []string {
	bestByGroup := map[string]string{}
	order := make([]string, 0, len(ids))
	for _, id := range ids {
		t, ok := d.Traits[id]
		if !ok {
			continue
		}
		g := t.Group
		if g == "" {
			g = id
		}
		prev, exists := bestByGroup[g]
		if !exists {
			bestByGroup[g] = id
			order = append(order, g)
		} else if t.Stage > d.Traits[prev].Stage {
			bestByGroup[g] = id
		}
	}
	out := make([]string, 0, len(order))
	for _, g := range order {
		out = append(out, bestByGroup[g])
	}
	return out
}

// HasTraitOrHigher reports whether owned contains req or a higher Stage in req's enhancement Group.
func (d *Data) HasTraitOrHigher(owned []string, req string) bool {
	if slices.Contains(owned, req) {
		return true
	}
	rt, ok := d.Traits[req]
	if !ok || rt.Group == "" {
		return false
	}
	for _, id := range owned {
		if ot, ok := d.Traits[id]; ok && ot.Group == rt.Group && ot.Stage >= rt.Stage {
			return true
		}
	}
	return false
}
