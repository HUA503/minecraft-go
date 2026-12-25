package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSkullVanillaTexturesDriveInventoryAndWorldMeshes(t *testing.T) {
	for _, skull := range inventory.SkullDefinitions() {
		if image, ok := GetOfficialImage(skull.Texture); !ok || image.Width < 32 || image.Height < 16 {
			t.Fatalf("missing bundled vanilla head texture %s (ok=%v, image=%v)", skull.Texture, ok, image)
		}
		faces := Textures[skull.ItemID]
		if faces == nil || faces.SideFaces[5] == nil {
			t.Fatalf("no extracted skull face texture for %s", skull.Name)
		}
		sprite := GetItemSprite16x16(skull.ItemID)
		visible := false
		for y := range sprite {
			for x := range sprite[y] {
				visible = visible || sprite[y][x]>>24 != 0
			}
		}
		if !visible {
			t.Fatalf("empty creative sprite for %s", skull.Name)
		}
		state := inventory.SkullBlockState(skull.ItemID, true, 2)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 1 && y == 1 && z == 1 {
				return state
			}
			return 0
		}, 0, 0, 0)
		found := false
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID == skull.ItemID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("wall skull %s produced no textured world geometry", skull.Name)
		}
	}
}
