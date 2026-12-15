package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestFlowerPotUsesBundledTextureAndOpenShellMesh(t *testing.T) {
	if _, ok := GetOfficialTexture("block", "flower_pot"); !ok {
		t.Fatal("missing bundled flower pot block texture")
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemFlowerPot); !ok {
		t.Fatal("missing flower pot creative item sprite")
	}
	blocks := map[[3]int32]int32{{3, 5, 7}: inventory.ItemFlowerPot}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 { return blocks[[3]int32{x, y, z}] }, 0, 0, 0)
	if len(mesh.Vertices) < 20 || IsOpaqueCube(inventory.ItemFlowerPot) {
		t.Fatalf("flower pot mesh vertices=%d opaque=%v", len(mesh.Vertices), IsOpaqueCube(inventory.ItemFlowerPot))
	}
	foundPotTexture, foundDirtTexture, foundInteriorDirtTop := false, false, false
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID == inventory.BlockTextureForState(inventory.ItemFlowerPot) {
			foundPotTexture = true
		} else if vertex.BlockID == inventory.BlockTextureForState(inventory.ItemDirt) {
			foundDirtTexture = true
			if vertex.FaceIndex == 2 && vertex.Y == 5+4.0/16 && vertex.U >= 6.0/16 && vertex.U <= 10.0/16 && vertex.V >= 6.0/16 && vertex.V <= 10.0/16 {
				foundInteriorDirtTop = true
			}
		} else {
			t.Fatalf("flower pot mesh uses unexpected texture ID %d", vertex.BlockID)
		}
		if vertex.X < 3+5.0/16 || vertex.X > 3+11.0/16 || vertex.Y < 5 || vertex.Y > 5+6.0/16 || vertex.Z < 7+5.0/16 || vertex.Z > 7+11.0/16 {
			t.Fatalf("flower pot mesh vertex escapes model bounds: %+v", vertex)
		}
	}
	if !foundPotTexture || !foundDirtTexture || !foundInteriorDirtTop {
		t.Fatalf("flower pot textures pot=%v dirt=%v interior-dirt-top=%v", foundPotTexture, foundDirtTexture, foundInteriorDirtTop)
	}
}

func TestPottedFlowerMeshIncludesPlantAndPot(t *testing.T) {
	potted, ok := inventory.PottedPlantBlockState(inventory.ItemDandelion)
	if !ok {
		t.Fatal("dandelion cannot be potted")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 1 && y == 2 && z == 3 {
			return potted
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	potTexture, plantTexture := false, false
	for _, vertex := range mesh.Vertices {
		potTexture = potTexture || vertex.BlockID == inventory.ItemFlowerPot
		plantTexture = plantTexture || vertex.BlockID == inventory.ItemDandelion
		if vertex.BlockID == inventory.ItemDandelion && (vertex.Y < 2+6.0/16 || vertex.Y > 2+15.0/16 || vertex.X < 1.25 || vertex.X > 1.75 || vertex.Z < 3.25 || vertex.Z > 3.75) {
			t.Fatalf("potted plant vertex outside scaled plant model: %+v", vertex)
		}
	}
	if !potTexture || !plantTexture {
		t.Fatalf("potted mesh textures pot=%v plant=%v", potTexture, plantTexture)
	}
}
