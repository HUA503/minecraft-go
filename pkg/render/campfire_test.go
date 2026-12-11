package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCampfireAssetsSpritesAndWorldMesh(t *testing.T) {
	for _, name := range []string{"campfire_fire", "campfire_log", "campfire_log_lit", "soul_campfire_fire", "soul_campfire_log_lit"} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Errorf("missing bundled campfire texture %q", name)
		}
	}
	for _, itemID := range []int32{inventory.ItemCampfire, inventory.ItemSoulCampfire} {
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("campfire item %d has no sprite", itemID)
		}
	}
	state := inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false)
	blocks := map[[3]int32]int32{{1, 1, 1}: state}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 { return blocks[[3]int32{x, y, z}] }, 0, 0, 0)
	foundFire := false
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID == inventory.CampfireFireTextureID {
			foundFire = true
			break
		}
	}
	if !foundFire {
		t.Fatal("lit campfire mesh has no flame geometry")
	}
	if IsOpaqueCube(state) {
		t.Fatal("campfire classified as opaque full cube")
	}
}
