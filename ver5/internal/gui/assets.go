package gui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"srpg/internal/assetpack"
	"srpg/internal/content"
	"srpg/internal/duel"
	"srpg/internal/duelview"
	"srpg/internal/scenemap"
	"srpg/internal/sprite"
)

func readAssetFile(path string) ([]byte, error) {
	return assetpack.ReadFile(path)
}

// Assets mirrors assets/graphics/index.json (built by tools/build_assets.py).
type propEntry struct {
	Rect   [4]int
	Pivot  [2]float64
	Layer  string
	Shadow *bool // false: no ground shadow under it in a story scene (shadows and overlays, cliffs); unset is true
	// ShadowMask is where a 3D prop's shadow falls, laid from its model (tools/build_extra.py), in place of its cast silhouette
	ShadowMask *struct {
		Rect  [4]int
		Pivot [2]int
	} `json:"shadow_mask"`
}

type Assets struct {
	Duels           duel.Scripts
	Bubble          *duelview.Bubble
	Dragon          *ebiten.Image // grey dragon pattern for narration
	Ruyi            *ebiten.Image // grey ruyi pattern for dialogue
	RuyiMean        float64       // the ruyi pattern's mean grey, 0–1, so a tint can set its mean colour (see ruyiPanel)
	BtnWood         *ebiten.Image // grayscale lacquered wood grain tile for buttons/cards
	BtnWoodMean     float64
	BtnSilk         *ebiten.Image // grayscale silk brocade tile for accent buttons
	BtnSilkMean     float64
	BtnMetal        *ebiten.Image // grayscale hammered metal tile for attack buttons
	BtnMetalMean    float64
	BtnRim          *ebiten.Image // grayscale 64x64 9-slice ornate button frame (corner 18px)
	DrawerTab       *drawerTabArt // pixel-art slim double-gold rail + bookmark ear pieces for sortie drawer
	Shou            *ebiten.Image // grey shou pattern for central windows
	VictoryRibbon   *ebiten.Image // ink-wash crimson-gold ribbon for the victory banner
	VictorySeal     *ebiten.Image // hand-carved vermilion "승전" seal for the victory banner
	VictoryGlow     *ebiten.Image // 32x32 cubic-falloff radial glow particle for additive haze/sparks
	groundPattern   *ebiten.Image
	grassTints      map[grassTintKey]*Assets      // the tiles and ground decoration with a map's grass, see grassAssets
	snowArt         *snowArt                      // the snow pictures of trees and bushes (tools/snow_props.py), nil without the sheet
	snowCopy        *Assets                       // these assets with the snow pictures put in the trees' places
	StatusIcons     map[string]*ebiten.Image
	Lib             *sprite.Library
	Tiles           map[int]Sprite
	TileShadow      map[int]Sprite
	Animations      map[string]TileAnimation
	Structures      map[string]Sprite
	Sites           map[string]Sprite // one-cell strongpoints (camp, village, castle, gates) at the characters' scale
	Rise            int
	CliffRise       int // how far a cliff block's top stands above its ground cell
	Maps            map[string]*MapArt
	portraits       map[string]*ebiten.Image // Look.Portrait -> ink-wash portrait, read through portrait on first use
	cutInPortraits  map[string]*ebiten.Image // Look.Portrait -> widescreen duel cut-in (.jpg), read through cutInPortrait on first use
	chronicle    map[string]*ebiten.Image // the chronicle graph's pictures, read through chronicleArt on first use
	inkMapImg    *ebiten.Image            // shared ink-wash base map (graphics/inkmap/map.png), read through inkBaseMap
	inkMapBounds *inkMapBounds            // its mercator bounds (graphics/inkmap/map.json)
	Props           map[string]Prop
	Scenery         *Scenery                 // ground decoration and pines; nil when graphics/map/scenery.json is absent
	diamonds        map[string]*ebiten.Image // game cell diamonds by colour (field_scene.go)
	floodSheet      *ebiten.Image            // flood water of every scenemap.DrawFlood tile at every frame (field_flood.go)
	floats          map[int][]*ebiten.Image  // flotsam on a flood by its art, one picture a flood frame (field_flood_debris.go)
	waterlines      map[[6]int]*ebiten.Image // foam lines round what stands in a flood, by shape, lag and frame (field_flood.go)
	SceneRules      *scenemap.Catalog        // the scene map rules (internal/scenemap) and the decoration's scatter
	Projectiles     Shots                    // thrown stones, their shadows and their landing dust
	Weather         Shots                    // battlefield weather pixel-art particles (rain, wind, fog, snow)
	effects         Shots                    // effects and their particles; read through effect, which adds a spell on first use
	spells          map[string]bool          // spell effects on disk under effects/spells, read the first time one plays
	surges          map[string]*Surge        // baked floods under effects/flood, read the first time one plays
	dir             string                   // the graphics directory
	Outside         Shots                    // pines and stones outside the battle area
	UI              Shots                    // UI pictures: window frame, marks, icons, unit bar
	// Anims are the looping strips by name (index.json "anims"): flame tongues and smoke puffs the code places, and
	// scene props that move (tree leaves, incense smoke), which play wherever a prop of that name stands
	Anims         map[string]FrameStrip
	preloader     *Preloader        // priority background preloader (urgentCh + bgCh)
	sceneMapPaths map[string]string // scene map ID -> relative path under dir (lazy when packed)
	effectsReady  bool
	projReady     bool
	weatherReady  bool
}

// FrameStrip is an animation whose frames are all the same size, drawn with one pivot.
type FrameStrip struct {
	Frames  []Sprite
	MS      int      // per frame; 0 for a strip stepped by something else (smoke ages)
	Shadows []Sprite // the ground shadow of each frame, for a prop whose outline moves; nil keeps the prop's own
}

// Prop is scene art at the characters' pixel scale (not K times larger like map tiles).
// Ground props (floors, bridges) are baked into the ground; the rest are depth sorted.
type Prop struct {
	Sprite
	Ground   bool
	NoShadow bool   // a story scene lays no ground shadow under it (index.json "shadow": false)
	Shadow   Sprite // its silhouette cast on the ground as the units' shadows are; nil Image for a ground prop or NoShadow
	Masked   bool   // Shadow comes from the mask its model gave (index.json "shadow_mask"); a wall line piece casts only then
}

// Sprite is an image whose pivot lands on the drawing position.
type Sprite struct {
	Image          *ebiten.Image
	PivotX, PivotY float64
}

type TileAnimation struct {
	Frames []int
	MS     int
}

// MapArt is a battle map's draw data in map pixels: cell (u, v) has its centre at
// ((u - v) * 16, (u + v + 1) * 8).
type MapArt struct {
	ID, Name    string
	W, H        int
	Tiles       []string
	Bounds      image.Rectangle
	Ground      []GroundTile
	Decorations []Decoration
	Props       []MapProp
	Native      bool
	Visual      [4]int
	SmallTiles  []string
	Deformed    bool // battle map: forests drawn as deformed cells, like villages
	SunkWater   bool // battle map: water lies sunkDepth below the ground behind earth banks (field_water.go)
	// SceneMap is set for a scene map of format 2, drawn by internal/scenemap's rules (field_scene.go); the fields
	// above it are filled from it for the code that reads any map (size, grid, glyphs).
	SceneMap *scenemap.Map
	Scene    bool               // a scenario scene: drawn without the shaded exterior, to the edge of its picture
	Grass    *content.GrassTint // the map's shade of grass, see grassAssets
	Snow     float64            // above 0 snow lies on the map: see snowAssets
}

// MapProp places a prop with its pivot at cell (U, V), fractions allowed. With U1, V1 it
// fills every cell from (U, V) to (U1, V1) (floors).
type MapProp struct {
	Name         string
	U, V, U1, V1 float64
	Fill         bool
}

type GroundTile struct {
	X, Y   int
	Layers []int
}
type Decoration struct {
	X, Y      int
	Animation string
	Phase     int
}

func loadRGBA(path string) (*image.RGBA, error) {
	b, err := readAssetFile(path)
	if err != nil {
		return nil, err
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	out := image.NewRGBA(im.Bounds())
	draw.Draw(out, out.Bounds(), im, im.Bounds().Min, draw.Src)
	return out, nil
}

// meanGrey is the mean of a grey picture's red channel, 0–1.
func meanGrey(im *image.RGBA) float64 {
	sum, n := 0, 0
	for i := 0; i < len(im.Pix); i += 4 {
		sum += int(im.Pix[i])
		n++
	}
	return float64(sum) / float64(max(1, n)) / 255
}

func patternGrey(im *image.RGBA) *image.RGBA {
	out := image.NewRGBA(im.Bounds())
	for i := 0; i < len(im.Pix); i += 4 {
		luma := (int(im.Pix[i])*299 + int(im.Pix[i+1])*587 + int(im.Pix[i+2])*114) / 1000
		v := uint8(max(0, min(255, 120+(luma-40)*3/2)))
		out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = v, v, v, im.Pix[i+3]
	}
	return out
}

// shadowed turns a black alpha-only shadow image into the shadow color.
func shadowed(im *image.RGBA, c color.RGBA) *ebiten.Image {
	for i := 0; i < len(im.Pix); i += 4 {
		a := uint32(im.Pix[i+3])
		im.Pix[i], im.Pix[i+1], im.Pix[i+2] = uint8(uint32(c.R)*a/255), uint8(uint32(c.G)*a/255), uint8(uint32(c.B)*a/255)
	}
	return ebiten.NewImageFromImage(im)
}

func LoadAssets(dir string, font *text.GoTextFaceSource, data *content.Data) (*Assets, error) {
	scripts, err := duel.FromData(data)
	if err != nil {
		return nil, err
	}
	bubble, err := duelview.LoadBubble(filepath.Join(dir, "ui", "speech-bubble"), font)
	if err != nil {
		return nil, err
	}
	dragon, err := loadRGBA(filepath.Join(dir, "ui", "dragon.png"))
	if err != nil {
		return nil, err
	}
	ruyi, err := loadRGBA(filepath.Join(dir, "ui", "ruyi-cloud-tile.png"))
	if err != nil {
		return nil, err
	}
	shou, err := loadRGBA(filepath.Join(dir, "ui", "shou-tile.png"))
	if err != nil {
		return nil, err
	}
	b, err := readAssetFile(filepath.Join(dir, "index.json"))
	if err != nil {
		return nil, err
	}
	var index struct {
		Tileset struct {
			Image      string
			Sprites    map[string][6]int
			Animations map[string]struct {
				Frames []int
				MS     int
			}
		}
		Maps       []string // narrative map artwork; battle maps come from content documents
		Structures struct {
			Image     string
			Cell      [2]int
			Pivot     [2]float64
			Rise      int
			CliffRise int `json:"cliff_rise"`
			Sprites   map[string]int
		}
		Sites struct {
			Image   string
			Cell    [2]int
			Pivot   [2]float64
			Sprites map[string]int
		}
		Shadows struct {
			Tileset struct {
				Image   string
				Sprites map[string][6]int
			}
		}
		ShadowRGB [3]uint8 `json:"shadow_rgb"`
		Props     struct {
			Image   string
			Sprites map[string]propEntry
		}
		Extra struct { // pictures of assets_candidate, packed by tools/build_extra.py; read as props
			Image   string
			Sprites map[string]propEntry
		}
		Terrain   string              // the hills, mountains and roads of tools/worldmap/gen_terrain.py: a sheet like Extra, read as props
		Mountains string              // the battle map's painted mountains of tools/mountains/build_mountains.py, read as props
		Anims     map[string]struct { // packed by tools/build_extra.py (flames, smoke, incense) and tools/build_tree_sway.py
			Image   string
			Rect    [4]int // frame 0; frame i lies i widths to the right
			Frames  int
			MS      int
			Pivot   [2]float64
			Shadows bool // every frame casts its own ground shadow
		}
	}
	if err = json.Unmarshal(b, &index); err != nil {
		return nil, err
	}
	ruyiGrey := patternGrey(ruyi)
	a := &Assets{Bubble: bubble, Dragon: ebiten.NewImageFromImage(dragon), Ruyi: ebiten.NewImageFromImage(ruyiGrey), RuyiMean: meanGrey(ruyiGrey), Shou: ebiten.NewImageFromImage(patternGrey(shou)), Duels: scripts, Tiles: map[int]Sprite{}, TileShadow: map[int]Sprite{},
		Animations: map[string]TileAnimation{}, Structures: map[string]Sprite{}, Sites: map[string]Sprite{}, Maps: map[string]*MapArt{},
		Rise: index.Structures.Rise, CliffRise: index.Structures.CliffRise, portraits: map[string]*ebiten.Image{}, cutInPortraits: map[string]*ebiten.Image{}, Props: map[string]Prop{}}
	if im, err := loadRGBA(filepath.Join(dir, "ui", "btn-wood-tile.png")); err == nil {
		a.BtnWood, a.BtnWoodMean = ebiten.NewImageFromImage(im), meanGrey(im)
	}
	if im, err := loadRGBA(filepath.Join(dir, "ui", "btn-silk-tile.png")); err == nil {
		a.BtnSilk, a.BtnSilkMean = ebiten.NewImageFromImage(im), meanGrey(im)
	}
	if im, err := loadRGBA(filepath.Join(dir, "ui", "btn-metal-tile.png")); err == nil {
		a.BtnMetal, a.BtnMetalMean = ebiten.NewImageFromImage(im), meanGrey(im)
	}
	if im, err := loadRGBA(filepath.Join(dir, "ui", "btn-rim-9slice.png")); err == nil {
		a.BtnRim = ebiten.NewImageFromImage(im)
	}
	a.DrawerTab = loadDrawerTabArt(filepath.Join(dir, "ui", "drawer-tab"))
	statusPixels, err := loadRGBA(filepath.Join(dir, "status", "icons.png"))
	if err != nil {
		return nil, err
	}
	statusIndex, err := readAssetFile(filepath.Join(dir, "status", "icons.json"))
	if err != nil {
		return nil, err
	}
	var statusRects map[string][4]int
	if err := json.Unmarshal(statusIndex, &statusRects); err != nil {
		return nil, err
	}
	statusSheet := ebiten.NewImageFromImage(statusPixels)
	a.StatusIcons = make(map[string]*ebiten.Image, len(statusRects))
	for key, r := range statusRects {
		a.StatusIcons[key] = statusSheet.SubImage(image.Rect(r[0], r[1], r[0]+r[2], r[1]+r[3])).(*ebiten.Image)
	}
	shade := color.RGBA{index.ShadowRGB[0], index.ShadowRGB[1], index.ShadowRGB[2], 255}
	pack, _ := assetpack.Default()
	a.preloader = NewPreloader(2)
	spritesDir := filepath.Join(dir, "..", "sprites")
	loadSprite := func(id string) (*sprite.Sheet, error) {
		v, err := a.preloader.Urgent("spr:"+id, func() (any, error) {
			raw, err := readAssetFile(filepath.Join(spritesDir, id+".spr"))
			if err != nil {
				return nil, err
			}
			return sprite.Decode(raw)
		})
		if err != nil || v == nil {
			return nil, err
		}
		return v.(*sprite.Sheet), nil
	}
	a.Lib = sprite.NewLazyLibrary(loadSprite, shade)
	if pack != nil {
		for _, k := range pack.List("sprites/") {
			if strings.HasSuffix(k, ".spr") {
				id := strings.TrimSuffix(strings.TrimPrefix(k, "sprites/"), ".spr")
				a.preloader.Enqueue("spr:"+id, func() (any, error) {
					raw, err := pack.Read(k)
					if err != nil {
						return nil, err
					}
					return sprite.Decode(raw)
				})
			}
		}
	} else {
		if sprPaths, err := filepath.Glob(filepath.Join(spritesDir, "*.spr")); err == nil {
			for _, sp := range sprPaths {
				id := strings.TrimSuffix(filepath.Base(sp), ".spr")
				p := sp
				a.preloader.Enqueue("spr:"+id, func() (any, error) {
					return sprite.Load(p)
				})
			}
		}
	}
	tiles, err := loadRGBA(filepath.Join(dir, index.Tileset.Image))
	if err != nil {
		return nil, err
	}
	sheet := ebiten.NewImageFromImage(tiles)
	for id, r := range index.Tileset.Sprites {
		n, _ := strconv.Atoi(id)
		a.Tiles[n] = Sprite{cut(sheet, image.Rect(r[0], r[1], r[0]+r[2], r[1]+r[3])), float64(r[4]), float64(r[5])}
	}
	for name, v := range index.Tileset.Animations {
		a.Animations[name] = TileAnimation{v.Frames, v.MS}
	}
	shadowTiles, err := loadRGBA(filepath.Join(dir, index.Shadows.Tileset.Image))
	if err != nil {
		return nil, err
	}
	shadowSheet := shadowed(shadowTiles, shade)
	for id, r := range index.Shadows.Tileset.Sprites {
		n, _ := strconv.Atoi(id)
		a.TileShadow[n] = Sprite{cut(shadowSheet, image.Rect(r[0], r[1], r[0]+r[2], r[1]+r[3])), float64(r[4]), float64(r[5])}
	}
	st, err := loadRGBA(filepath.Join(dir, index.Structures.Image))
	if err != nil {
		return nil, err
	}
	stSheet := ebiten.NewImageFromImage(st)
	w, h := index.Structures.Cell[0], index.Structures.Cell[1]
	for name, i := range index.Structures.Sprites {
		a.Structures[name] = Sprite{cut(stSheet, image.Rect(i*w, 0, (i+1)*w, h)),
			index.Structures.Pivot[0], index.Structures.Pivot[1]}
	}
	si, err := loadRGBA(filepath.Join(dir, index.Sites.Image))
	if err != nil {
		return nil, err
	}
	siSheet := ebiten.NewImageFromImage(si)
	for name, i := range index.Sites.Sprites {
		w, h := index.Sites.Cell[0], index.Sites.Cell[1]
		a.Sites[name] = Sprite{cut(siSheet, image.Rect(i*w, 0, (i+1)*w, h)), index.Sites.Pivot[0], index.Sites.Pivot[1]}
	}
	type propSheet struct {
		Image   string
		Sprites map[string]propEntry
	}
	sheetList := []propSheet{{index.Props.Image, index.Props.Sprites}, {index.Extra.Image, index.Extra.Sprites}}
	for _, path := range []string{index.Terrain, index.Mountains} {
		if path == "" {
			continue
		}
		raw, err := readAssetFile(filepath.Join(dir, path))
		if err != nil {
			return nil, err
		}
		var sheet propSheet
		if err := json.Unmarshal(raw, &sheet); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		sheetList = append(sheetList, sheet)
	}
	// Decode all prop sheets in parallel across CPU cores.
	sheetPix := make([]*image.RGBA, len(sheetList))
	sheetErrs := make([]error, len(sheetList))
	var sheetWG sync.WaitGroup
	for idx, sheet := range sheetList {
		if sheet.Image == "" {
			continue
		}
		sheetWG.Add(1)
		go func(i int, imgPath string) {
			defer sheetWG.Done()
			sheetPix[i], sheetErrs[i] = loadRGBA(filepath.Join(dir, imgPath))
		}(idx, sheet.Image)
	}
	sheetWG.Wait()
	for i, sheet := range sheetList {
		if sheet.Image == "" {
			continue
		}
		if sheetErrs[i] != nil {
			return nil, sheetErrs[i]
		}
		pix := sheetPix[i]
		prSheet := ebiten.NewImageFromImage(pix)
		for name, p := range sheet.Sprites {
			r := image.Rect(p.Rect[0], p.Rect[1], p.Rect[0]+p.Rect[2], p.Rect[1]+p.Rect[3])
			pr := Prop{Sprite: Sprite{cut(prSheet, r), p.Pivot[0], p.Pivot[1]}, Ground: p.Layer == "ground",
				NoShadow: p.Shadow != nil && !*p.Shadow}
			if m := p.ShadowMask; m != nil && !pr.Ground && !pr.NoShadow {
				mr := image.Rect(m.Rect[0], m.Rect[1], m.Rect[0]+m.Rect[2], m.Rect[1]+m.Rect[3])
				sd := sprite.MaskShadow(pix.SubImage(mr).(*image.RGBA), m.Pivot)
				pr.Shadow = Sprite{ebiten.NewImageFromImage(sprite.Tint(sd.Image, shade)), float64(sd.Pivot[0]), float64(sd.Pivot[1])}
				pr.Masked = true
			} else if !pr.Ground && !pr.NoShadow {
				pr.Shadow = castShadow(pix.SubImage(r).(*image.RGBA), p.Pivot, shade)
			}
			a.Props[name] = pr
		}
	}
	// the walls of the battle map are the clean ones: no seam where one wall cell meets the next
	for i := 0; i < 16; i++ {
		if clean, ok := a.Props[fmt.Sprintf("wall_clean_%02d", i)]; ok {
			a.Structures[fmt.Sprintf("wall_%02d", i)] = clean.Sprite
		}
	}
	applyIsoShadows(a, shade)
	a.Anims = map[string]FrameStrip{}
	type animSheet struct {
		pix *image.RGBA
		img *ebiten.Image
	}
	strips := map[string]animSheet{} // the trees share one sheet
	for name, e := range index.Anims {
		sh, ok := strips[e.Image]
		if !ok {
			pix, err := loadRGBA(filepath.Join(dir, e.Image))
			if err != nil {
				return nil, err
			}
			sh = animSheet{pix, ebiten.NewImageFromImage(pix)}
			strips[e.Image] = sh
		}
		im, sheet := sh.pix, sh.img
		strip := FrameStrip{MS: e.MS}
		x, y, w, h := e.Rect[0], e.Rect[1], e.Rect[2], e.Rect[3]
		for i := range e.Frames {
			r := image.Rect(x+i*w, y, x+(i+1)*w, y+h)
			strip.Frames = append(strip.Frames, Sprite{cut(sheet, r), e.Pivot[0], e.Pivot[1]})
			if e.Shadows {
				strip.Shadows = append(strip.Shadows, castShadow(im.SubImage(r).(*image.RGBA), e.Pivot, shade))
			}
		}
		a.Anims[name] = strip
	}
	if a.SceneRules, err = scenemap.LoadCatalog(dir); err != nil {
		return nil, err
	}
	a.sceneMapPaths = map[string]string{}
	if pack != nil {
		// Defer scene-map parsing to background preloader / urgent on-demand lookup.
		for _, path := range index.Maps {
			id := strings.TrimSuffix(filepath.Base(path), ".json")
			a.sceneMapPaths[id] = path
			p := path
			a.preloader.Enqueue("scenemap:"+id, func() (any, error) {
				b, err := readAssetFile(filepath.Join(dir, p))
				if err != nil {
					return nil, err
				}
				sm, ok, err := scenemap.Parse(b)
				if err != nil || !ok {
					return nil, err
				}
				return sceneMapArt(sm), nil
			})
		}
	} else {
		for _, path := range index.Maps {
			b, err := readAssetFile(filepath.Join(dir, path))
			if err != nil {
				return nil, err
			}
			sm, ok, err := scenemap.Parse(b)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			if !ok {
				return nil, fmt.Errorf("%s: a scene map is of format %d", path, scenemap.Format)
			}
			a.Maps[sm.ID] = sceneMapArt(sm)
		}
	}
	if a.Scenery, err = loadScenery(dir); err != nil {
		return nil, err
	}
	if a.snowArt, err = loadSnowArt(dir); err != nil {
		return nil, err
	}
	a.dir = dir
	// Defer heavy effects PNG decoding (53 MB) to background preloader + urgent on-demand GPU upload.
	a.Projectiles = Shots{}
	a.Weather = Shots{}
	a.effects = Shots{}
	for _, shotName := range []string{"effects/fx", "effects/projectiles", "effects/weather"} {
		sn := shotName
		a.preloader.Enqueue("shots:"+sn, func() (any, error) {
			return decodeShotsCPU(dir, sn)
		})
	}
	a.spells = map[string]bool{}
	if pack != nil {
		for _, k := range pack.List("graphics/effects/spells/") {
			if strings.HasSuffix(k, ".json") {
				a.spells[strings.TrimSuffix(filepath.Base(k), ".json")] = true
			}
		}
	} else {
		spellFiles, _ := filepath.Glob(filepath.Join(dir, "effects", "spells", "*.json"))
		for _, f := range spellFiles {
			a.spells[strings.TrimSuffix(filepath.Base(f), ".json")] = true
		}
	}
	if a.Outside, err = LoadShots(dir, "map/outside"); err != nil {
		return nil, err
	}
	if a.UI, err = LoadShots(dir, "ui/ui"); err != nil {
		return nil, err
	}
	if im, err := loadRGBA(filepath.Join(dir, "ui", "victory-ribbon.png")); err == nil {
		a.VictoryRibbon = ebiten.NewImageFromImage(im)
	}
	if im, err := loadRGBA(filepath.Join(dir, "ui", "victory-seal.png")); err == nil {
		a.VictorySeal = ebiten.NewImageFromImage(im)
	}
	if im, err := loadRGBA(filepath.Join(dir, "ui", "victory-glow.png")); err == nil {
		a.VictoryGlow = ebiten.NewImageFromImage(im)
	}
	return a, nil
}

// portrait is the ink-wash portrait of that name (graphics/portraits/<name>.png), read the first time it is shown:
// there are more than a hundred and a scene shows a few. nil when there is none.
func (a *Assets) portrait(name string) *ebiten.Image {
	if im, ok := a.portraits[name]; ok || name == "" {
		return im
	}
	var im *ebiten.Image
	if pix, err := loadRGBA(filepath.Join(a.dir, "portraits", name+".png")); err == nil {
		im = ebiten.NewImageFromImage(pix)
	} else if !os.IsNotExist(err) {
		log.Printf("portrait %s: %v", name, err)
	}
	a.portraits[name] = im
	return im
}

// cutInPortrait is the widescreen duel cut-in image (graphics/portraits/cutin/<name>.jpg), read on first use.
func (a *Assets) cutInPortrait(name string) *ebiten.Image {
	if im, ok := a.cutInPortraits[name]; ok || name == "" {
		return im
	}
	var im *ebiten.Image
	if pix, err := loadRGBA(filepath.Join(a.dir, "portraits", "cutin", name+".jpg")); err == nil {
		im = ebiten.NewImageFromImage(pix)
	} else if !os.IsNotExist(err) {
		log.Printf("cutin portrait %s: %v", name, err)
	}
	a.cutInPortraits[name] = im
	return im
}

func (a *Assets) ensureEffects() {
	if a.effectsReady {
		return
	}
	a.effectsReady = true
	v, err := a.preloader.Urgent("shots:effects/fx", func() (any, error) {
		return decodeShotsCPU(a.dir, "effects/fx")
	})
	if err == nil && v != nil {
		maps.Copy(a.effects, buildShotsGPU(v.(*rawShots)))
	}
}

func (a *Assets) ensureProjectiles() Shots {
	if !a.projReady {
		a.projReady = true
		v, err := a.preloader.Urgent("shots:effects/projectiles", func() (any, error) {
			return decodeShotsCPU(a.dir, "effects/projectiles")
		})
		if err == nil && v != nil {
			a.Projectiles = buildShotsGPU(v.(*rawShots))
		}
	}
	return a.Projectiles
}

func (a *Assets) ensureWeather() Shots {
	if !a.weatherReady {
		a.weatherReady = true
		v, err := a.preloader.Urgent("shots:effects/weather", func() (any, error) {
			return decodeShotsCPU(a.dir, "effects/weather")
		})
		if err == nil && v != nil {
			a.Weather = buildShotsGPU(v.(*rawShots))
		}
	}
	return a.Weather
}

func (a *Assets) ensureSceneMap(id string) *MapArt {
	if art := a.Maps[id]; art != nil {
		return art
	}
	path, ok := a.sceneMapPaths[id]
	if !ok {
		return nil
	}
	v, err := a.preloader.Urgent("scenemap:"+id, func() (any, error) {
		b, err := readAssetFile(filepath.Join(a.dir, path))
		if err != nil {
			return nil, err
		}
		sm, ok, err := scenemap.Parse(b)
		if err != nil || !ok {
			return nil, err
		}
		return sceneMapArt(sm), nil
	})
	if err != nil || v == nil {
		return nil
	}
	art := v.(*MapArt)
	a.Maps[id] = art
	return art
}

// lookupEffect is the effect of that name. A spell's sheet (effects/spells/<name>) is read the first time it is asked
// for: the spells together are larger than every other picture, and a battle plays only a few of them.
func (a *Assets) lookupEffect(name string) (Shot, bool) {
	a.ensureEffects()
	if s, ok := a.effects[name]; ok || !a.spells[name] {
		return s, ok
	}
	shots, err := LoadShots(a.dir, "effects/spells/"+name)
	if err != nil {
		log.Printf("spell effect %s: %v", name, err)
		delete(a.spells, name)
		return Shot{}, false
	}
	maps.Copy(a.effects, shots)
	s, ok := a.effects[name]
	return s, ok
}

// effect is lookupEffect without the found flag; a missing effect has no frames.
func (a *Assets) effect(name string) Shot {
	s, _ := a.lookupEffect(name)
	return s
}

// sceneMapArt fills the common map fields from a format 2 scene map.
func sceneMapArt(m *scenemap.Map) *MapArt {
	b := m.Bounds()
	art := &MapArt{ID: m.ID, Name: m.Name, W: m.Size[0], H: m.Size[1], Native: true, Scene: true, SceneMap: m, Grass: m.Grass,
		Visual: [4]int{m.Origin[0], m.Origin[1], m.W(), m.H()}, SmallTiles: m.Ground, Bounds: image.Rect(b[0], b[1], b[2], b[3])}
	for v := range m.Size[1] {
		row := make([]byte, m.Size[0])
		for u := range row {
			row[u] = m.Glyph(2*u, 2*v)
		}
		art.Tiles = append(art.Tiles, string(row))
	}
	return art
}

// TileFrame is the sprite id of a tileset animation at a clock time.
func (a *Assets) TileFrame(name string, ms float64) int {
	t := a.Animations[name]
	return t.Frames[int(ms/float64(t.MS))%len(t.Frames)]
}

// castShadow is the ground shadow of a picture standing on pivot, tinted c.
func castShadow(img *image.RGBA, pivot [2]float64, c color.RGBA) Sprite {
	sd := sprite.ImageShadow(img, [2]int{int(math.Round(pivot[0])), int(math.Round(pivot[1]))})
	return Sprite{ebiten.NewImageFromImage(sprite.Tint(sd.Image, c)), float64(sd.Pivot[0]), float64(sd.Pivot[1])}
}
