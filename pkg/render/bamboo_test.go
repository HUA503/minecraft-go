package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestBambooUsesNarrowBlockGeometryAndOfficialSprite(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemBamboo); got != "bamboo" {
		t.Fatalf("bamboo texture name=%q", got)
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 4 && (y == 4 || y == 5) && z == 4 {
			return inventory.ItemBamboo
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	if len(mesh.Vertices) == 0 {
		t.Fatal("bamboo produced no mesh")
	}
	foundSmallLeaves, foundLargeLeaves := false, false
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID == inventory.ItemBamboo && (vertex.X < 4.37 || vertex.X > 4.63 || vertex.Z < 4.37 || vertex.Z > 4.63) {
			t.Fatalf("bamboo mesh vertex outside narrow stalk bounds: %+v", vertex)
		}
		foundSmallLeaves = foundSmallLeaves || vertex.BlockID == inventory.BambooSmallLeavesTextureID
		foundLargeLeaves = foundLargeLeaves || vertex.BlockID == inventory.BambooLargeLeavesTextureID
	}
	if !foundSmallLeaves || !foundLargeLeaves {
		t.Fatalf("bamboo leaf geometry small=%v large=%v", foundSmallLeaves, foundLargeLeaves)
	}
}
