package content

import (
	"fmt"
	"slices"
	"strings"
)

// walkRef is where a walk (an explore file) stands in the story: its chapter, and its place in that chapter's nodes.
type walkRef struct {
	file           string
	chapter, order int
}

// walkRefs lists the walks the chapters' explore nodes open, in story order.
func (d *Data) walkRefs() []walkRef {
	var out []walkRef
	for ci, c := range d.Chapters {
		for oi, id := range c.Nodes {
			if n := d.Node(id); n.Kind == "explore" {
				out = append(out, walkRef{file: n.Explore, chapter: ci, order: oi})
			}
		}
	}
	return out
}

// telling returns the route suffix ("연의" or "가상") when an act belongs to one of the two split tellings;
// a chapter of one telling never comes before a chapter of the other, since the player plays only one of them.
func telling(act string) string {
	if _, tail, ok := strings.Cut(act, "-"); ok && (tail == "연의" || tail == "가상") {
		return tail
	}
	return ""
}

// before reports whether the player can have walked a before walking b: an earlier chapter, or an earlier node of
// the same chapter, of the same telling.
func (d *Data) before(a, b walkRef) bool {
	if a.chapter == b.chapter {
		return a.order < b.order
	}
	if a.chapter > b.chapter {
		return false
	}
	ca, cb := d.Chapters[a.chapter], d.Chapters[b.chapter]
	ta, tb := telling(ca.Act), telling(cb.Act)
	return !(ta != "" && tb != "" && ta != tb)
}

// soldIn is the equipment and item ids the shops of a walk sell, in any of its areas.
func (d *Data) soldIn(file string) map[string]bool {
	out := map[string]bool{}
	if x := d.Explores[file]; x != nil {
		for _, a := range x.Areas {
			for _, p := range a.People {
				if p.Shop != "" {
					for _, id := range d.Shops[p.Shop].Items {
						out[id] = true
					}
				}
			}
		}
	}
	return out
}

// NewStock is what shop sells in the walk of explore file that no walk the player can have taken before it sold:
// the goods a crier near the shop's door tells of. Nothing is new in the walks of the first chapter, which hold the
// opening stock, and a walk that no chapter opens has nothing new. The ids come in the shop's order.
func (d *Data) NewStock(file, shop string) []string {
	if len(d.Chapters) == 0 {
		return nil
	}
	walks := d.walkRefs()
	at := slices.IndexFunc(walks, func(w walkRef) bool { return w.file == file })
	if at < 0 || walks[at].chapter == 0 {
		return nil
	}
	sold := map[string]bool{}
	for _, w := range walks {
		if w.file != file && d.before(w, walks[at]) {
			for id := range d.soldIn(w.file) {
				sold[id] = true
			}
		}
	}
	var out []string
	for _, id := range d.Shops[shop].Items {
		if !sold[id] {
			out = append(out, id)
		}
	}
	return out
}

// StockName is the name an equipment or item id is shown by.
func (d *Data) StockName(id string) string {
	if e, ok := d.Equipment[id]; ok {
		return e.Name
	}
	return d.Items[id].Name
}

// missingManualNames returns the display names of ItemLearnTrait items in NewStock(file, shop)
// that do not appear in texts (ignoring spaces).
func (d *Data) missingManualNames(file, shop string, texts ...string) []string {
	stock := d.NewStock(file, shop)
	if len(stock) == 0 {
		return nil
	}
	joined := strings.ReplaceAll(strings.Join(texts, " "), " ", "")
	var miss []string
	for _, id := range stock {
		if d.Items[id].Effect != ItemLearnTrait {
			continue
		}
		name := d.StockName(id)
		if !strings.Contains(joined, strings.ReplaceAll(name, " ", "")) {
			miss = append(miss, name)
		}
	}
	return miss
}

// CrierChatter returns p.Chatter with auto-generated "<item> 팝니다!" bubbles appended for any ItemLearnTrait
// item in NewStock not already named in p.Chatter, so randomized manuals stay accurate.
func (d *Data) CrierChatter(file string, p *ExplorePerson) string {
	if p == nil {
		return ""
	}
	shop, ok := strings.CutPrefix(p.Notice, "shop:")
	if !ok {
		return p.Chatter
	}
	miss := d.missingManualNames(file, shop, strings.Split(p.Chatter, "|")...)
	if len(miss) == 0 {
		return p.Chatter
	}
	var parts []string
	if p.Chatter != "" {
		parts = append(parts, p.Chatter)
	}
	for _, name := range miss {
		parts = append(parts, name+" 팝니다!")
	}
	return strings.Join(parts, "|")
}

// CrierTalk returns p.Talk with one auto-generated line appended that lists any ItemLearnTrait item names in
// NewStock not already mentioned in p.Talk, keeping the crier's dialogue accurate under randomized manuals.
func (d *Data) CrierTalk(file, speaker string, p *ExplorePerson) []Line {
	if p == nil {
		return nil
	}
	shop, ok := strings.CutPrefix(p.Notice, "shop:")
	if !ok {
		return p.Talk
	}
	var said []string
	for _, l := range p.Talk {
		said = append(said, l[1])
	}
	miss := d.missingManualNames(file, shop, said...)
	if len(miss) == 0 {
		return p.Talk
	}
	sp := speaker
	if sp == "" && len(p.Talk) > 0 {
		sp = p.Talk[0][0]
	}
	out := slices.Clone(p.Talk)
	out = append(out, Line{sp, fmt.Sprintf("새로 들어온 물건은 %s 이오.", strings.Join(miss, ", "))})
	return out
}
