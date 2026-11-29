package gui

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"srpg/internal/content"
	"srpg/internal/scenes"
	"srpg/internal/session"
	"srpg/internal/sprite"
)

func TestSplitLines(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []line
	}{
		{"title as speaker", "도원결의: 의용군을 일으킨다.", []line{{speakers: []string{"도원결의"}, text: "의용군을 일으킨다."}}},
		{"plain", "황건적의 난 — 출전 준비", []line{{text: "황건적의 난 — 출전 준비"}}},
		{"two speakers", "유비: 뜻을 세웁시다. 관우·장비: 함께하겠습니다.", []line{
			{speakers: []string{"유비"}, text: "뜻을 세웁시다."},
			{speakers: []string{"관우", "장비"}, text: "함께하겠습니다."},
		}},
		{"narration then speaker", "동탁 타도군 일어나다. 유비: 나아갑시다.", []line{
			{text: "동탁 타도군 일어나다."},
			{speakers: []string{"유비"}, text: "나아갑시다."},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := splitLines(c.text); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestNodeLinesBySpeakerFieldNotByText(t *testing.T) {
	d, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	g := &Game{S: &session.Session{Data: d}}
	say := g.nodeLines(content.Node{Kind: "say", Speaker: "guanyu·zhangfei", Text: "생사를 함께하겠습니다. 유비: 이것은 화자 표시가 아닙니다."})
	if want := []line{{speakers: []string{"관우", "장비"}, text: "생사를 함께하겠습니다. 유비: 이것은 화자 표시가 아닙니다."}}; !reflect.DeepEqual(say, want) {
		t.Fatalf("say: %+v", say)
	}
	if got := g.nodeLines(content.Node{Kind: "narrate", Text: "동탁 타도군 일어나다."}); !reflect.DeepEqual(got, []line{{text: "동탁 타도군 일어나다."}}) {
		t.Fatalf("narrate: %+v", got)
	}
	if got := g.nodeLines(content.Node{Kind: "choice", Text: "도원결의: 의용군을 일으킨다."}); !reflect.DeepEqual(got, []line{{speakers: []string{"도원결의"}, text: "의용군을 일으킨다."}}) {
		t.Fatalf("choice: %+v", got)
	}
}

func TestWrapAndParticle(t *testing.T) {
	t.Run("wrap at spaces", func(t *testing.T) {
		if got := wrap("이번 턴 적 옆을 지나가도 멈추지 않습니다", 12); got != "이번 턴 적 옆을\n지나가도 멈추지\n않습니다" {
			t.Fatalf("%q", got)
		}
	})
	t.Run("particle", func(t *testing.T) {
		for name, want := range map[string]string{"장비": "장비와", "관우": "관우와", "여포": "여포와", "화웅": "화웅과"} {
			if got := with(name); got != want {
				t.Fatalf("%s: %s", name, got)
			}
		}
	})
}

func TestScenesData(t *testing.T) {
	book, err := scenes.Load("../../assets/scenes")
	if err != nil {
		t.Fatal(err)
	}
	d, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	sheets, err := sprite.LoadDir("../../assets/sprites")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../../assets/graphics/index.json")
	if err != nil {
		t.Fatal(err)
	}
	var index struct {
		Props, Extra struct{ Sprites map[string]json.RawMessage }
	}
	if err := json.Unmarshal(b, &index); err != nil {
		t.Fatal(err)
	}
	env := sceneEnv(d, func(id string) *sprite.Sheet { return sheets[id] }, func(name string) bool {
		return index.Props.Sprites[name] != nil || index.Extra.Sprites[name] != nil
	})
	for id, def := range book.Scenes {
		t.Run(id, func(t *testing.T) {
			for _, e := range scenes.Check(def, env) {
				t.Error(e)
			}
		})
	}
}

func TestCharacterArt(t *testing.T) {
	d, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	sheets, err := sprite.LoadDir("../../assets/sprites")
	if err != nil {
		t.Fatal(err)
	}
	for id, c := range d.Characters {
		sprites := []string{c.Look.Sprite, c.Look.Scene}
		for _, s := range c.Look.Sprites {
			sprites = append(sprites, s)
		}
		portraits := []string{c.Look.Portrait}
		for _, l := range c.Look.Later {
			sprites, portraits = append(sprites, l.Scene), append(portraits, l.Portrait)
		}
		for _, s := range sprites {
			if s != "" {
				if sheets[s] == nil {
					t.Errorf("%s: unknown sprite %q", id, s)
				}
			}
		}
		for _, p := range portraits {
			if p != "" {
				if _, err := os.Stat("../../assets/graphics/portraits/" + p + ".png"); err != nil {
					t.Errorf("%s: %v", id, err)
				}
			}
		}
		if c.Look.Faction != "" {
			if _, ok := d.Factions[c.Look.Faction]; !ok {
				t.Errorf("%s: unknown faction %q", id, c.Look.Faction)
			}
		}
		if sheets[d.Classes[c.Class].Sprite] == nil {
			t.Errorf("%s: unknown class sprite", id)
		}
	}
}

func TestStatusLabels(t *testing.T) {
	d, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	for id := range content.Statuses {
		if statusLabels[id] == "" {
			t.Errorf("status %s has no label", id)
		}
	}
	for id, s := range d.Skills {
		if skillSummary(s) == "" {
			t.Errorf("skill %s has no summary", id)
		}
	}
}

func TestMotion(t *testing.T) {
	scene := &sprite.Art{Animations: map[string]sprite.Animation{"idle": {}, "walk": {}, "action": {}}}
	combat := &sprite.Art{Animations: map[string]sprite.Animation{"idle": {}, "walk": {}, "attack": {}, "exhausted": {}}}
	for play, want := range map[string]string{"action": "action", "salute": "action", "toast": "action", "talk": "action", "exhausted": "action", "": ""} {
		if got := motion(scene, play); got != want {
			t.Errorf("%q: got %q, want %q", play, got, want)
		}
	}
	check(t, motion(combat, "salute"), "")
	check(t, motion(combat, "attack"), "attack")
	check(t, motion(combat, "exhausted"), "exhausted")
}
