package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestComposterUsesBundledTexturesForAllLevels(t *testing.T) {
	for _, name := range []string{"composter_side", "composter_top", "composter_bottom", "composter_compost", "composter_ready"} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Errorf("missing bundled composter texture %q", name)
		}
	}
	for level := 0; level <= 8; level++ {
		state := inventory.ComposterBlockState(level)
		textures := Textures[state]
		if textures == nil || textures.Top == (BlockTexture{}) || textures.Side == (BlockTexture{}) || textures.Bottom == (BlockTexture{}) {
			t.Errorf("composter level %d has missing face textures: %+v", level, textures)
		}
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemComposter); !ok {
		t.Fatal("composter has no creative item sprite")
	}
}

func TestComposterMeshShowsOpenCenterAndRisingCompost(t *testing.T) {
	state := inventory.ComposterBlockState(4)
	blocks := map[[3]int32]int32{{1, 1, 1}: state, {1, 0, 1}: inventory.ItemStone}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 { return blocks[[3]int32{x, y, z}] }, 0, 0, 0)
	foundSurface := false
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != state {
			continue
		}
		if vertex.Y > 1.49 && vertex.Y < 1.51 && vertex.X >= 1.125 && vertex.X <= 1.875 && vertex.Z >= 1.125 && vertex.Z <= 1.875 {
			foundSurface = true
		}
	}
	if !foundSurface {
		t.Fatal("mesh does not contain the compost surface inside the open shell")
	}
	if IsOpaqueCube(state) {
		t.Fatal("composter was classified as a full opaque cube")
	}
}
