package render

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestMapDataImageDecodesVanillaPaletteAndUnexploredPixels(t *testing.T) {
	data := world.MapData{ID: 1}
	data.Colors[0] = 0  // unexplored
	data.Colors[1] = 6  // grass, full base shade
	data.Colors[2] = 4  // grass, dark shade
	data.Colors[3] = 50 // water, full base shade
	image := MapDataImage(data)
	if image == nil || image.Width != 128 || image.Height != 128 || len(image.Pixels) != 128*128 {
		t.Fatalf("map image = %#v", image)
	}
	if image.Pixels[0] != 0 {
		t.Fatalf("unexplored pixel = %#08X, want transparent", image.Pixels[0])
	}
	if image.Pixels[1] != 0xFF7FB238 {
		t.Fatalf("full grass shade = %#08X", image.Pixels[1])
	}
	if image.Pixels[2] != 0xFF597D27 {
		t.Fatalf("dark grass shade = %#08X", image.Pixels[2])
	}
	if image.Pixels[3] != 0xFF4040FF {
		t.Fatalf("water shade = %#08X", image.Pixels[3])
	}
}

func TestMapDataImageWithPlayerOverlaysDirectionMarker(t *testing.T) {
	data := world.MapData{ID: 1, CenterX: 0, CenterZ: 0, Scale: 0}
	base := MapDataImage(data)
	marked := MapDataImageWithPlayer(data, 0, 0, 0)
	if marked == nil || marked.Width != 128 {
		t.Fatalf("marked map image = %#v", marked)
	}
	center := 64*128 + 64
	if marked.Pixels[center] == base.Pixels[center] || marked.Pixels[center] != 0xFFFFFFFF {
		t.Fatalf("player marker center = %#08X, base=%#08X", marked.Pixels[center], base.Pixels[center])
	}
	if marked.Pixels[66*128+64] != 0xFFFF5555 {
		t.Fatalf("south-facing arrow tip = %#08X", marked.Pixels[66*128+64])
	}
	westMarker := MapDataImageWithPlayer(data, 0, 0, -90)
	if westMarker.Pixels[64*128+66] != 0xFFFF5555 {
		t.Fatalf("negative-yaw arrow tip = %#08X", westMarker.Pixels[64*128+66])
	}
	diagonalMarker := MapDataImageWithPlayer(data, 0, 0, 45)
	if diagonalMarker.Pixels[65*128+63] != 0xFFFF5555 {
		t.Fatalf("diagonal arrow tip = %#08X", diagonalMarker.Pixels[65*128+63])
	}
	for _, invalidYaw := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got := MapDataImageWithPlayer(data, 0, 0, invalidYaw); got == nil || got.Pixels[center] != base.Pixels[center] {
			t.Fatalf("invalid yaw %v should omit the arrow", invalidYaw)
		}
	}
	outside := MapDataImageWithPlayer(data, 1000, 1000, 0)
	if outside.Pixels[center] != base.Pixels[center] {
		t.Fatal("out-of-map player unexpectedly drew a marker")
	}
}

func TestMapDataImageWithPlayersDrawsEachCarrier(t *testing.T) {
	data := world.MapData{ID: 1, CenterX: 0, CenterZ: 0, Scale: 0}
	marked := MapDataImageWithPlayers(data, []MapPlayerMarker{
		{X: 0, Z: 0, Yaw: 0},
		{X: 32, Z: 0, Yaw: -90},
		{X: math.NaN(), Z: 0, Yaw: 0},
	})
	if marked == nil {
		t.Fatal("map with player markers is nil")
	}
	if got := marked.Pixels[64*128+64]; got != 0xFFFFFFFF {
		t.Fatalf("first carrier center pixel = %#08X", got)
	}
	secondX := 96
	if got := marked.Pixels[64*128+secondX]; got != 0xFFFFFFFF {
		t.Fatalf("second carrier center pixel = %#08X", got)
	}
	if got := marked.Pixels[64*128+secondX+2]; got != 0xFFFF5555 {
		t.Fatalf("second carrier west-facing tip = %#08X", got)
	}
}

func TestMapDataImageWithPlayersDrawsPersistentBannerMarker(t *testing.T) {
	data := world.MapData{ID: 1, CenterX: 0, CenterZ: 0, Scale: 1, Banners: []world.MapBannerMarker{{X: -1, Y: 64, Z: -1, Color: "red"}}}
	image := MapDataImageWithPlayers(data, nil)
	if image == nil {
		t.Fatal("map image is nil")
	}
	sprite, ok := GetOfficialImage("map/decorations/red_banner.png")
	if !ok || sprite.Width != 8 || sprite.Height != 8 {
		t.Fatalf("official red banner map sprite=%+v present=%v, want 8x8", sprite, ok)
	}
	left, top := 64-sprite.Width/2, 64-sprite.Height/2
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			var want uint32
			sx, sy := x-left, y-top
			if sx >= 0 && sx < sprite.Width && sy >= 0 && sy < sprite.Height {
				want = sprite.Pixels[sy*sprite.Width+sx]
			}
			if got := image.Pixels[y*128+x]; got != want {
				t.Fatalf("map pixel (%d,%d)=%#08X want official sprite pixel %#08X", x, y, got, want)
			}
		}
	}
}

func TestMapBannerSpritesIncludeEveryVanillaDyeColor(t *testing.T) {
	for _, color := range []string{"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray", "light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black"} {
		path := "map/decorations/" + color + "_banner.png"
		if data, err := EmbeddedTextures.ReadFile("assets/textures/" + path); err != nil || len(data) == 0 {
			t.Errorf("embedded %s banner map sprite missing: bytes=%d err=%v", color, len(data), err)
		}
		image, ok := GetOfficialImage(path)
		if !ok || image.Width != 8 || image.Height != 8 {
			t.Errorf("%s banner map sprite=%+v present=%v, want 8x8", color, image, ok)
		}
	}
}

func TestScaledMapPlayerMarkerFloorsBlockDeltaBeforeIntegerScale(t *testing.T) {
	data := world.MapData{ID: 2, CenterX: 0, CenterZ: 0, Scale: 1}
	image := MapDataImageWithPlayer(data, -1, -1, 0)
	if image == nil {
		t.Fatal("scaled map image is nil")
	}
	vanillaPixel := 64*128 + 64
	if image.Pixels[vanillaPixel] != 0xFFFFFFFF {
		t.Fatalf("marker at negative one-block delta landed at wrong pixel: center=%#08X", image.Pixels[vanillaPixel])
	}
	if image.Pixels[63*128+63] == 0xFFFFFFFF {
		t.Fatal("marker incorrectly used floor(delta/scale) instead of floor(delta)/scale")
	}
}

func TestMapMarkerPixelUsesVanillaIntegerDivisionForNegativeDeltas(t *testing.T) {
	for _, test := range []struct {
		position float64
		center   int32
		scale    uint8
		want     int
	}{
		{-1, 0, 1, 64}, {-2, 0, 1, 63}, {-3, 0, 1, 63},
		{1, 0, 1, 64}, {2, 0, 1, 65}, {-1, 0, 0, 63},
	} {
		if got := mapMarkerPixel(test.position, test.center, test.scale); got != test.want {
			t.Errorf("mapMarkerPixel(%v,%d,%d)=%d want %d", test.position, test.center, test.scale, got, test.want)
		}
	}
}
