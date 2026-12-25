package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCopperGolemStatuesUseVanillaTextureAndRenderEveryPose(t *testing.T) {
	image, ok := GetOfficialImage("entity/copper_golem/copper_golem.png")
	if !ok || image.Width < 56 || image.Height < 32 {
		t.Fatalf("copper golem atlas unavailable: ok=%t image=%v", ok, image)
	}
	for _, definition := range inventory.CopperGolemStatueDefinitions() {
		if Textures[definition.ItemID] == nil {
			t.Fatalf("missing statue voxel texture for %s", definition.Name)
		}
		icon, ok := GetOfficialItemSprite(definition.ItemID)
		if !ok {
			t.Fatalf("missing statue inventory icon for %s", definition.Name)
		}
		visible := false
		for y := range icon {
			for x := range icon[y] {
				visible = visible || icon[y][x]>>24 != 0
			}
		}
		if !visible {
			t.Fatalf("empty statue inventory icon for %s", definition.Name)
		}
		for pose := inventory.CopperGolemPoseStanding; pose <= inventory.CopperGolemPoseStar; pose++ {
			state := inventory.CopperGolemStatueBlockState(definition.ItemID, pose, 1, false)
			mesh := BuildSectionMesh(func(x, y, z int32) int32 {
				if x == 1 && y == 1 && z == 1 {
					return state
				}
				return 0
			}, 0, 0, 0)
			if len(mesh.Vertices) < 24 {
				t.Fatalf("statue %s pose %d has only %d mesh vertices", definition.Name, pose, len(mesh.Vertices))
			}
			for _, vertex := range mesh.Vertices {
				if vertex.BlockID != definition.ItemID {
					t.Fatalf("pose %d mesh texture ID=%d, want %d", pose, vertex.BlockID, definition.ItemID)
				}
			}
		}
	}
}
