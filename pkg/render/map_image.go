package render

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/world"
)

var vanillaMapBaseColors = [64]uint32{
	0: 0x00000000,
	1: 0xFF7FB238, 2: 0xFFF7E9A3, 3: 0xFFC7C7C7, 4: 0xFFFF0000,
	5: 0xFFA0A0FF, 6: 0xFFA7A7A7, 7: 0xFF007C00, 8: 0xFFFFFFFF,
	9: 0xFFA4A8B8, 10: 0xFF976D4D, 11: 0xFF707070, 12: 0xFF4040FF,
	13: 0xFF8F7748, 14: 0xFFFFFCF5, 15: 0xFFD87F33, 16: 0xFFB24CD8,
	17: 0xFF6699D8, 18: 0xFFE5E533, 19: 0xFF7FCC19, 20: 0xFFF27FA5,
	21: 0xFF4C4C4C, 22: 0xFF999999, 23: 0xFF4C7F99, 24: 0xFF7F3FB2,
	25: 0xFF334CB2, 26: 0xFF664C33, 27: 0xFF667F33, 28: 0xFF993333,
	29: 0xFF191919, 30: 0xFFFAEE4D, 31: 0xFF5CDBD5, 32: 0xFF4A80FF,
	33: 0xFF00D93A, 34: 0xFF815631, 35: 0xFF700200, 36: 0xFFD1B1A1,
	37: 0xFF9F5224, 38: 0xFF95576C, 39: 0xFF706C8A, 40: 0xFFBA8524,
	41: 0xFF677535, 42: 0xFFA04D4E, 43: 0xFF392923, 44: 0xFF876B62,
	45: 0xFF575C5C, 46: 0xFF7A4958, 47: 0xFF4C3E5C, 48: 0xFF4C3223,
	49: 0xFF4C522A, 50: 0xFF8E3C2E, 51: 0xFF251610, 52: 0xFFBD3031,
	53: 0xFF943F61, 54: 0xFF5C191D, 55: 0xFF167E86, 56: 0xFF3A8E8C,
	57: 0xFF562C3E, 58: 0xFF14B485, 59: 0xFF646464, 60: 0xFFD8AF93,
	61: 0xFF7FA796,
}

// MapDataImage expands vanilla's compact map palette bytes to an RGBA raster.
// Shade variants are encoded in the low two bits; an unexplored (zero) pixel
// stays transparent so callers can show the parchment beneath it.
func MapDataImage(data world.MapData) *RawImage {
	if world.ValidateMapData(data) != nil {
		return nil
	}
	image := &RawImage{Width: world.MapDataSide, Height: world.MapDataSide, Pixels: make([]uint32, world.MapDataSide*world.MapDataSide)}
	shadeFactors := [...]uint32{180, 220, 255, 135}
	for index, encoded := range data.Colors {
		base := int(encoded >> 2)
		if base == 0 || base >= len(vanillaMapBaseColors) {
			continue
		}
		color := vanillaMapBaseColors[base]
		factor := shadeFactors[encoded&3]
		red := ((color >> 16) & 0xFF) * factor / 255
		green := ((color >> 8) & 0xFF) * factor / 255
		blue := (color & 0xFF) * factor / 255
		image.Pixels[index] = 0xFF000000 | red<<16 | green<<8 | blue
	}
	return image
}

// MapPlayerMarker is one map-carrying player's position and facing.
type MapPlayerMarker struct {
	X, Z float64
	Yaw  float64
}

// MapDataImageWithPlayer draws one player's arrow over the saved map raster.
func MapDataImageWithPlayer(data world.MapData, x, z, yaw float64) *RawImage {
	return MapDataImageWithPlayers(data, []MapPlayerMarker{{X: x, Z: z, Yaw: yaw}})
}

// MapDataImageWithPlayers draws the markers of all active carriers of this
// map ID over the saved raster.
func MapDataImageWithPlayers(data world.MapData, players []MapPlayerMarker) *RawImage {
	image := MapDataImage(data)
	if image == nil || data.Scale > 4 {
		return image
	}
	for _, banner := range data.Banners {
		drawMapBannerMarker(image, data, banner)
	}
	for _, player := range players {
		drawMapPlayerMarker(image, data, player)
	}
	return image
}

var mapBannerPalette = map[string]uint32{
	"white": 8, "orange": 15, "magenta": 16, "light_blue": 17, "yellow": 18,
	"lime": 19, "pink": 20, "gray": 21, "light_gray": 22, "cyan": 23,
	"purple": 24, "blue": 25, "brown": 26, "green": 27, "red": 28, "black": 29,
}

func drawMapBannerMarker(image *RawImage, data world.MapData, marker world.MapBannerMarker) {
	base, ok := mapBannerPalette[marker.Color]
	if !ok {
		return
	}
	px := mapMarkerPixel(float64(marker.X), data.CenterX, data.Scale)
	py := mapMarkerPixel(float64(marker.Z), data.CenterZ, data.Scale)
	if px < 2 || py < 2 || px >= image.Width-2 || py >= image.Height-2 {
		return
	}
	color := vanillaMapBaseColors[base]
	set := func(dx, dy int, rgba uint32) { image.Pixels[(py+dy)*image.Width+px+dx] = rgba }
	for _, p := range [][2]int{{0, -2}, {-1, -1}, {0, -1}, {1, -1}, {-2, 0}, {-1, 0}, {0, 0}, {1, 0}, {2, 0}, {-1, 1}, {0, 1}, {1, 1}, {0, 2}} {
		set(p[0], p[1], 0xFF202020)
	}
	for _, p := range [][2]int{{0, -1}, {-1, 0}, {0, 0}, {1, 0}, {0, 1}} {
		set(p[0], p[1], color)
	}
}

func drawMapPlayerMarker(image *RawImage, data world.MapData, player MapPlayerMarker) {
	if math.IsNaN(player.X) || math.IsInf(player.X, 0) || math.IsNaN(player.Z) || math.IsInf(player.Z, 0) ||
		math.IsNaN(player.Yaw) || math.IsInf(player.Yaw, 0) {
		return
	}
	px := mapMarkerPixel(player.X, data.CenterX, data.Scale)
	py := mapMarkerPixel(player.Z, data.CenterZ, data.Scale)
	if px < 2 || py < 2 || px >= image.Width-2 || py >= image.Height-2 {
		return
	}
	// Black outline keeps the vanilla white direction arrow visible on bright
	// terrain colors and transparent parchment alike.
	set := func(dx, dy int, color uint32) { image.Pixels[(py+dy)*image.Width+px+dx] = color }
	for _, p := range [][2]int{{0, -2}, {-1, -1}, {0, -1}, {1, -1}, {-2, 0}, {-1, 0}, {0, 0}, {1, 0}, {2, 0}, {-1, 1}, {0, 1}, {1, 1}, {0, 2}} {
		set(p[0], p[1], 0xFF202020)
	}
	normalizedYaw := math.Mod(player.Yaw, 360)
	if normalizedYaw < 0 {
		normalizedYaw += 360
	}
	for _, p := range [][2]int{{0, 0}, {0, -1}, {-1, 0}, {1, 0}, {0, 1}} {
		set(p[0], p[1], 0xFFFFFFFF)
	}
	angle := normalizedYaw * math.Pi / 180
	tipX := int(math.Round(-math.Sin(angle) * 2))
	tipY := int(math.Round(math.Cos(angle) * 2))
	set(tipX, tipY, 0xFFFF5555)
}

// mapMarkerPixel follows MapItem's coordinate order: floor the block delta,
// divide the integer delta by the scale (truncating toward zero), then offset
// to the raster center. Dividing before flooring misplaces negative deltas on
// scaled maps by one pixel.
func mapMarkerPixel(position float64, center int32, scale uint8) int {
	if math.IsNaN(position) || math.IsInf(position, 0) || scale > 4 {
		return -1
	}
	blockScale := int(1) << scale
	delta := int(math.Floor(position - float64(center)))
	return world.MapDataSide/2 + delta/blockScale
}
