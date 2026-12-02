package autoplay

import (
	"fmt"
	"slices"
	"strings"
)

// StrategyFlags are the flags a strategy string may join with "+": each adds its weight to the genome, so any
// of them can be on together. Trait flags (t-) steer what officers learn, sortie flags (s-) who goes out,
// deputy flags (d-, one at most) who backs whom.
var StrategyFlags = []string{
	"t-attack", "t-guard", "t-heal", "t-debuff", "t-deputy", "t-unique",
	"s-mounted", "s-civil", "s-ranged", "s-diverse", "s-core",
	"d-none", "d-trait",
	"x-low", "x-mid", "x-high", "x-buff", "t-buff",
}

// Strategy returns the genome g with the flags of s ("t-attack+s-civil+d-trait"; "" or "base" is g itself).
func Strategy(g Genome, s string) (Genome, error) {
	if s == "" || s == "base" {
		return g, nil
	}
	deputy := 0
	for _, f := range strings.Split(s, "+") {
		if !slices.Contains(StrategyFlags, f) {
			return g, fmt.Errorf("unknown strategy flag %q", f)
		}
		switch f {
		case "t-attack":
			g[gTone+slices.Index(tones, "attack")] += 2
		case "t-guard":
			g[gTone+slices.Index(tones, "guard")] += 2
		case "t-heal":
			g[gTone+slices.Index(tones, "heal")] += 2
		case "t-debuff":
			g[gTone+slices.Index(tones, "debuff")] += 2
		case "t-deputy":
			g[gDeputyFx] += 3
		case "t-unique":
			g[gRecommend] += 2
		case "s-mounted":
			g[gSortieMounted] += 10
		case "s-civil":
			g[gSortieCivil] += 10
		case "s-ranged":
			g[gSortieRanged] += 10
		case "s-diverse":
			g[gSortieDiverse] += 8
		case "s-core":
			g[gSortieCore] += 20
		case "x-low":
			g[gXP] += .3
		case "x-mid":
			g[gXP] += 1
		case "x-high":
			g[gXP] += 3
		case "x-buff":
			g[gBuffXP] = 1
		case "t-buff":
			g[gTone+slices.Index(tones, "buff")] += 2
		case "d-none":
			g[gDeputy], deputy = 1e9, deputy+1
		case "d-trait":
			g[gDeputyTrait], deputy = .03, deputy+1
		}
	}
	if deputy > 1 {
		return g, fmt.Errorf("strategy %q names more than one deputy flag", s)
	}
	return g, nil
}
