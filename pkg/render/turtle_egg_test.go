package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestTurtleEggTexturesAndStateMesh(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemSuspiciousSand); got != "suspicious_sand_0" {
		t.Fatalf("suspicious sand item texture=%q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemSuspiciousSand); !ok || Textures[inventory.ItemSuspiciousSand] == nil {
		t.Fatal("suspicious sand icon or block texture is unavailable")
	}
	if image, ok := GetOfficialImage("block/suspicious_sand_0.png"); !ok || image.Width != 16 || image.Height != 16 {
		t.Fatalf("suspicious sand official texture=%+v loaded=%v", image, ok)
	}
	if got := GetOfficialItemTextureName(inventory.ItemTurtleEgg); got != "turtle_egg" {
		t.Fatalf("turtle egg item texture=%q", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemTurtleEgg); !ok || Textures[inventory.ItemTurtleEgg] == nil {
		t.Fatal("turtle egg icon or block texture is unavailable")
	}
	for hatch, texture := range []string{"turtle_egg", "turtle_egg_slightly_cracked", "turtle_egg_very_cracked"} {
		textureID := inventory.TurtleEggTextureBase + int32(hatch)
		if got := inventory.ExtendedBlockItemTextureName(textureID); got != texture {
			t.Errorf("hatch %d texture name=%q, want %q", hatch, got, texture)
		}
		if Textures[textureID] == nil {
			t.Errorf("hatch %d block texture is not loaded", hatch)
		}
		state := inventory.TurtleEggBlockState(3, hatch)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return 0
		}, 0, 0, 0)
		if len(mesh.Vertices) < 3*6*4 {
			t.Errorf("hatch %d turtle egg mesh has only %d vertices", hatch, len(mesh.Vertices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != textureID {
				t.Errorf("hatch %d mesh references texture ID %d, want %d", hatch, vertex.BlockID, textureID)
				break
			}
		}
	}
}
