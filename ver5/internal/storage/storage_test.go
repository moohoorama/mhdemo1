package storage

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"reflect"
	"srpg/internal/content"
	"srpg/internal/core"
	"testing"
)

func TestSlotsChecksumAndAtomicFailure(t *testing.T) {
	d, err := content.Load("../testdata/mini")
	if err != nil {
		t.Fatal(err)
	}
	s := Store{t.TempDir()}
	a := core.New(d, 2).Snapshot()
	if err = s.Save("1", a, nil, false); err != nil {
		t.Fatal(err)
	}
	b, err := s.Load("1")
	if err != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("roundtrip", err)
	}
	if err = s.Save("1", a, nil, false); err == nil {
		t.Fatal("overwrite lacks intent")
	}
	a.Revision = 2
	if err = s.Save("1", a, nil, true); err != nil {
		t.Fatal(err)
	}
	b, _ = s.Load("1")
	if b.Revision != 2 {
		t.Fatal("overwrite")
	}
	if err = s.Save(fmt.Sprint(SlotCount+1), a, nil, true); err == nil {
		t.Fatal("slot past the last")
	}
	for i := 2; i <= SlotCount; i++ {
		if err = s.Save(fmt.Sprint(i), a, nil, true); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Save(fmt.Sprint(SlotCount), a, nil, true); err != nil {
		t.Fatal(err)
	}
	if err = s.Save("auto", a, nil, true); err == nil {
		t.Fatal("legacy auto slot")
	}
	if len(s.Slots()) != SlotCount {
		t.Fatal("slot count")
	}
	p := filepath.Join(s.Dir, "save-1.json.gz")
	bytes, _ := os.ReadFile(p)
	if err = os.WriteFile(p, append(bytes, []byte("broken")...), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Load("1"); err == nil {
		t.Fatal("corrupt save")
	}
	if err = os.WriteFile(p, bytes, 0600); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(s.Dir, "blocked")
	_ = os.WriteFile(blocked, []byte("file"), 0600)
	if err = (Store{Dir: blocked}).Save("1", a, nil, true); err == nil {
		t.Fatal("expected write failure")
	}
	after, _ := os.ReadFile(p)
	if !reflect.DeepEqual(bytes, after) {
		t.Fatal("failed write damaged existing slot")
	}
}
func TestSettingsIndependent(t *testing.T) {
	s := Store{t.TempDir()}
	v, err := s.LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, 1, v.Speed)
	assert.Equal(t, 2, v.ExploreZoom)
	assert.Equal(t, 2, v.BattleZoom)
	v.Speed, v.ExploreZoom, v.BattleZoom = 4, 3, 1
	v.Replay = "one"
	v.Color = true
	v.TextDelayMS = 5
	if err := s.SaveSettings(v); err != nil {
		t.Fatal(err)
	}
	read, err := s.LoadSettings()
	if err != nil || read != v {
		t.Fatal(read, err)
	}
	bad := v
	bad.Replay = "unknown"
	if err = s.SaveSettings(bad); err == nil {
		t.Fatal("invalid setting saved")
	}
	read, _ = s.LoadSettings()
	if read != v {
		t.Fatal("invalid setting replaced current")
	}
}

func TestDamagePctSetting(t *testing.T) {
	v := DefaultSettings()
	assert.Equal(t, 80, v.DamageScale())
	for _, p := range ScalePcts {
		v.DamagePct = p
		assert.NoError(t, v.Validate())
		assert.Equal(t, p, v.DamageScale())
	}
	v.DamagePct = 40
	assert.Error(t, v.Validate())

	x := DefaultSettings()
	assert.Equal(t, 80, x.XPScale())
	x.XPPct = 90
	assert.NoError(t, x.Validate())
	x.XPPct = 50
	assert.Error(t, x.Validate())
}

func TestSettingsOrientation(t *testing.T) {
	for _, o := range []string{"", "portrait", "auto"} {
		s := DefaultSettings()
		s.Orientation = o
		assert.NoError(t, s.Validate(), o)
	}
	s := DefaultSettings()
	s.Orientation = "landscape"
	assert.Error(t, s.Validate())
}
