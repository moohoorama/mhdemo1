package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"

	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
)

type secondPlayer struct {
	inner     autoplay.Player
	d         *content.Data
	first     map[string]string
	second    map[string]string
	origTrait map[string][]string
}

func (p *secondPlayer) syncTraits(e *core.Engine) {
	obs := e.Observe()
	for _, c := range obs.Characters {
		sec, ok := p.second[c.ID]
		if !ok || sec == "" {
			continue
		}
		fst := p.first[c.ID]
		hasFirst := slices.Contains(c.Learned, fst)
		hasSecond := slices.Contains(c.Learned, sec)
		ch := p.d.Characters[c.ID]
		if hasFirst && !hasSecond {
			out := []string{sec}
			for _, t := range p.origTrait[c.ID] {
				if t != sec {
					out = append(out, t)
				}
			}
			ch.Traits = out
		} else {
			ch.Traits = slices.Clone(p.origTrait[c.ID])
		}
		p.d.Characters[c.ID] = ch
	}
}

func (p *secondPlayer) Name() string { return p.inner.Name() }
func (p *secondPlayer) Prepare(e *core.Engine, try int) {
	p.syncTraits(e)
	p.inner.Prepare(e, try)
}
func (p *secondPlayer) Learn(e *core.Engine) core.Command {
	p.syncTraits(e)
	return p.inner.Learn(e)
}
func (p *secondPlayer) Act(e *core.Engine, actor string) core.Command {
	return p.inner.Act(e, actor)
}

func makeData() *content.Data {
	d, err := content.Load("/tmp/srpg_assets_b10/data")
	if err != nil {
		panic(err)
	}
	d.Characters["chendao"] = content.Character{
		Name:      "진도",
		Class:     "light_infantry",
		Stats:     [6]int{76, 72, 65, 72, 74, 72},
		Level:     3,
		Playable:  true,
		Traits:    []string{"physical_ward", "discipline", "bodyguard"},
		Learn:     []string{"physical_ward", "discipline", "bodyguard"},
		Equipment: []string{"copper_sword", "leather_armor"},
	}
	for i := range d.Nodes {
		if d.Nodes[i].ID == "c05-reunion" {
			nextID := d.Nodes[i].Next
			if nextID == "" && i+1 < len(d.Nodes) {
				nextID = d.Nodes[i+1].ID
			}
			d.Nodes[i].Next = "c05-chendao-join"
			d.Nodes = append(d.Nodes, content.Node{
				ID:        "c05-chendao-join",
				Kind:      "join",
				Character: "chendao",
				Next:      nextID,
			})
			break
		}
	}
	for i := range d.Stages {
		switch d.Stages[i].ID {
		case "B05", "B06", "B07", "B08":
			d.Stages[i].Max = 5
		}
	}
	return d
}

type evalRes struct {
	meanRet float64
	sdRet   float64
	medRet  float64
	minRet  int
	maxRet  int
	meanRnd float64
	b06     float64
	b07     float64
	b09     float64
	b10     float64
	stucks  int
	rets    []int
	learned map[string]string
}

func evalConfig(firstMap, secondMap map[string]string, sem chan struct{}) evalRes {
	const N = 10
	type one struct {
		totRet, totRnd, b06, b07, b09, b10 int
		stuck                              bool
		learned                            map[string]string
	}
	outs := make([]one, N)
	var wg sync.WaitGroup
	for si := 0; si < N; si++ {
		wg.Add(1)
		go func(si int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			d := makeData()
			orig := map[string][]string{}
			for id := range firstMap {
				orig[id] = slices.Clone(d.Characters[id].Traits)
			}
			tname := func(id string) string {
				if t, ok := d.Traits[id]; ok {
					return t.Name
				}
				return id
			}
			sp := &secondPlayer{
				inner:     autoplay.NewGrowthPlayer(d),
				d:         d,
				first:     firstMap,
				second:    secondMap,
				origTrait: orig,
			}
			rep, err := autoplay.Run(d, sp, autoplay.Options{
				Difficulty: "hard",
				Route:      "romance",
				Seed:       uint64(si + 1),
				Tries:      10,
				Resortie:   true,
				Stages:     10,
			})
			if err != nil {
				panic(err)
			}
			var o one
			o.learned = map[string]string{}
			for _, sr := range rep.Stages {
				ret := sr.Tries - 1
				if !sr.Won {
					o.stuck = true
					ret += 10
				}
				o.totRet += ret
				o.totRnd += sr.Rounds
				switch sr.Stage {
				case "B06":
					o.b06 = ret
				case "B07":
					o.b07 = ret
				case "B09":
					o.b09 = ret
				case "B10":
					o.b10 = ret
					if si == 0 {
						for _, u := range sr.Sortie {
							var trs []string
							for _, x := range u.Learned {
								trs = append(trs, tname(x))
							}
							o.learned[u.ID] = fmt.Sprintf("Lv%d[%s]", u.Level, strings.Join(trs, ","))
						}
					}
				}
			}
			outs[si] = o
		}(si)
	}
	wg.Wait()

	res := evalRes{rets: make([]int, N), learned: outs[0].learned}
	sumRet, sumRnd, sum06, sum07, sum09, sum10 := 0, 0, 0, 0, 0, 0
	for i, o := range outs {
		res.rets[i] = o.totRet
		sumRet += o.totRet
		sumRnd += o.totRnd
		sum06 += o.b06
		sum07 += o.b07
		sum09 += o.b09
		sum10 += o.b10
		if o.stuck {
			res.stucks++
		}
	}
	res.meanRet = float64(sumRet) / N
	res.meanRnd = float64(sumRnd) / N
	res.b06 = float64(sum06) / N
	res.b07 = float64(sum07) / N
	res.b09 = float64(sum09) / N
	res.b10 = float64(sum10) / N
	sq := 0.0
	for _, v := range res.rets {
		diff := float64(v) - res.meanRet
		sq += diff * diff
	}
	res.sdRet = math.Sqrt(sq / N)
	sorted := slices.Clone(res.rets)
	slices.Sort(sorted)
	res.minRet, res.maxRet = sorted[0], sorted[N-1]
	res.medRet = float64(sorted[4]+sorted[5]) / 2.0
	return res
}

func better(a, b evalRes) bool {
	if a.meanRet != b.meanRet {
		return a.meanRet < b.meanRet
	}
	if a.medRet != b.medRet {
		return a.medRet < b.medRet
	}
	return a.meanRnd < b.meanRnd
}

func cloneMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func main() {
	d0 := makeData()
	tname := func(id string) string {
		if t, ok := d0.Traits[id]; ok {
			return t.Name
		}
		return id
	}
	cname := func(id string) string {
		if c, ok := d0.Characters[id]; ok {
			return c.Name
		}
		return id
	}

	firstMap := map[string]string{
		"guanyu":   "opening",
		"liubei":   "exhort",
		"zhangfei": "roar",
		"jianyong": "supply",
		"chendao":  "physical_ward",
		"fangong":  "footwork",
		"zhaoyun":  "breakthrough",
	}
	bestSecond := map[string]string{
		"guanyu":   "grass_footing",
		"liubei":   "diagonal",
		"zhangfei": "grass_footing",
		"jianyong": "accuracy_up",
		"chendao":  "diagonal",
		"fangong":  "counter_art",
		"zhaoyun":  "grass_footing",
	}

	type officerSpec struct {
		id    string
		cands []string
	}
	specs := []officerSpec{
		{"guanyu", []string{"grass_footing", "dash", "accuracy_up", "charge_aim", "intimidate"}},
		{"liubei", []string{"diagonal", "fire", "brace_prep", "benevolence", "chivalry", "fortune", "ambition"}},
		{"zhangfei", []string{"grass_footing", "dash", "accuracy_up", "hundred_foes", "grit"}},
		{"jianyong", []string{"accuracy_up", "evade_up", "aim_prep", "snipe_prep", "dispirit", "relief", "cheer"}},
		{"chendao", []string{"diagonal", "fire", "brace_prep", "discipline"}},
		{"fangong", []string{"counter_art", "fire", "spirit_prep", "firecraft"}},
		{"zhaoyun", []string{"grass_footing", "dash", "accuracy_up", "versatile", "lone_warrior", "terrain_footing"}},
	}

	sem := make(chan struct{}, runtime.NumCPU())

	f, err := os.Create("../result/20261208/allies-2nd-trait-b10/report.md")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	log := func(format string, args ...any) {
		s := fmt.Sprintf(format, args...)
		fmt.Print(s)
		os.Stdout.Sync()
		f.WriteString(s)
		f.Sync()
	}

	log("# 아군 7명 2번째 특성 전체 풀 10시드 탐색 (B01~B10 계교까지)\n\n")
	log("- 조건: `growth` AI, 매우 어려움(`hard`), 연의(`romance`), `-resortie -tries 10`, **10시드(`seed=1~10`)**\n")
	log("- 편성: `B04` 직후 진도 합류 + `B05~B08 Max=5`\n")
	log("- 방식: 각 장수의 1순위 특성 고정 후, `B10` 전 습득 가능한 **2번째 특성(개인+병종 풀)**을 장수별로 순차 좌표하강법 탐색\n\n")

	baseRes := evalConfig(firstMap, bestSecond, sem)
	bestRes := baseRes
	log("## 기준선 (기본 1순위 + 병종 Plan 2순위)\n")
	log("- 평균 재도전: **%.2f** (SD=%.2f, 중앙=%.1f, 범위=%d~%d) | 총턴: **%.1f** | B06=%.1f B07=%.1f B09=%.1f B10=%.1f | 시드별: `%v`\n\n",
		baseRes.meanRet, baseRes.sdRet, baseRes.medRet, baseRes.minRet, baseRes.maxRet,
		baseRes.meanRnd, baseRes.b06, baseRes.b07, baseRes.b09, baseRes.b10, baseRes.rets)

	for _, sp := range specs {
		id := sp.id
		cur := bestSecond[id]
		log("## %s (1순위: %s, 현재 2순위: %s)\n\n", cname(id), tname(firstMap[id]), tname(cur))
		log("| 2순위 후보 | 비용 | 평균 재도전 | SD | 중앙값 | 범위 | 총턴 | B09 | B10 | 시드별 | B10(s1) |\n")
		log("|---|---:|---:|---:|---:|---|---:|---:|---:|---|---|\n")

		candRes := make([]evalRes, len(sp.cands))
		var wg sync.WaitGroup
		for i, tid := range sp.cands {
			if tid == cur {
				candRes[i] = bestRes
				continue
			}
			wg.Add(1)
			go func(i int, tid string) {
				defer wg.Done()
				sm := cloneMap(bestSecond)
				sm[id] = tid
				candRes[i] = evalConfig(firstMap, sm, sem)
			}(i, tid)
		}
		wg.Wait()

		bestIdx := 0
		for i, tid := range sp.cands {
			r := candRes[i]
			mark := ""
			if tid == cur {
				mark = " *(현재)*"
			}
			log("| %s%s | %d | %.2f | %.2f | %.1f | %d~%d | %.1f | %.1f | %.1f | `%v` | %s |\n",
				tname(tid), mark, d0.Traits[tid].Cost, r.meanRet, r.sdRet, r.medRet, r.minRet, r.maxRet,
				r.meanRnd, r.b09, r.b10, r.rets, r.learned[id])
			if better(r, candRes[bestIdx]) {
				bestIdx = i
			}
		}
		if better(candRes[bestIdx], bestRes) {
			bestSecond[id] = sp.cands[bestIdx]
			bestRes = candRes[bestIdx]
			log("\n=> **채택**: %s 2순위 = **%s** (평균 재도전 **%.2f**, 총턴 **%.1f**)\n\n",
				cname(id), tname(bestSecond[id]), bestRes.meanRet, bestRes.meanRnd)
		} else {
			log("\n=> **유지**: %s 2순위 = **%s** (평균 재도전 **%.2f**, 총턴 **%.1f**)\n\n",
				cname(id), tname(bestSecond[id]), bestRes.meanRet, bestRes.meanRnd)
		}
	}

	log("## 최종 최고 2순위 조합 요약 (B01~B10, 10시드)\n\n")
	log("- 평균 재도전: **%.2f → %.2f** (SD=%.2f, 중앙=%.1f) | 총턴: **%.1f → %.1f** | B09: %.1f→%.1f, B10: %.1f→%.1f\n\n",
		baseRes.meanRet, bestRes.meanRet, bestRes.sdRet, bestRes.medRet,
		baseRes.meanRnd, bestRes.meanRnd, baseRes.b09, bestRes.b09, baseRes.b10, bestRes.b10)
	for _, sp := range specs {
		id := sp.id
		log("- **%s**: 1순위 `%s` → 2순위 **`%s`** | B10(s1): %s\n",
			cname(id), tname(firstMap[id]), tname(bestSecond[id]), bestRes.learned[id])
	}
}
