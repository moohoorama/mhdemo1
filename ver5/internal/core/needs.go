package core

import (
	"slices"
	"strings"

	"srpg/internal/content"
)

// TraitIdle tells whether trait does nothing for officer id for want of what its Needs ask of the unit: the
// class, and the spells cast with deputy as the deputy ("" keeps the one the officer has).
func (e *Engine) TraitIdle(id, deputy, trait string) bool {
	c := e.char(id)
	needs := e.data.Traits[trait].Needs
	if c == nil || len(needs) == 0 {
		return false
	}
	if deputy != "" {
		with := *c
		with.Deputy = deputy
		c = &with
	}
	has := e.abilities(c)
	for _, need := range needs {
		if !slices.ContainsFunc(strings.Split(need, "|"), func(n string) bool { return has[n] }) {
			return true
		}
	}
	return false
}

// abilities are the Need tokens officer c's unit meets with its class, traits and spells.
func (e *Engine) abilities(c *Character) map[string]bool {
	cl := e.class(c)
	owned := e.traits(c)
	mounted := contains(cl.Tags, content.TagMounted)
	has := map[string]bool{
		content.NeedMounted: mounted,
		content.NeedMelee:   cl.Attack == content.AttackMelee,
		content.NeedNoMelee: cl.Attack != content.AttackMelee,
		content.NeedRanged:  cl.Attack == content.AttackRanged,
	}
	for _, id := range e.skills(c) {
		s := e.data.Skills[id]
		for _, k := range s.Categories() {
			has[content.NeedSpellOf+k] = true
		}
		if s.Kind != content.KindPhysical && s.Mode != content.ModeSelf {
			has[content.NeedSpell] = true
			has[content.NeedSingleSpell] = has[content.NeedSingleSpell] || s.Shape == content.ShapeSingle
		}
	}
	has[content.NeedDebuff] = has[content.NeedSpellOf+content.SpellScheme]
	for _, t := range owned {
		for k, v := range e.data.Traits[t].Effects {
			switch {
			case v <= 0:
			case k == content.FxMountedRange:
				has[content.NeedRanged] = has[content.NeedRanged] || mounted
			case k == content.FxPalmRange:
				has[content.NeedRanged] = true
			case strings.HasPrefix(k, content.FxHitDebuff), strings.HasPrefix(k, content.FxRout), k == content.FxChargeShock,
				strings.HasPrefix(k, content.FxSpellStat) && has[content.NeedSpellOf+content.SpellAttack]:
				has[content.NeedDebuff] = true
			}
		}
	}
	return has
}
