package render

import (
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
