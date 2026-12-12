package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestLeverUsesOfficialTextureAndPartialWorldMesh(t *testing.T) {
	if _, ok := GetOfficialTexture("block", "lever"); !ok {
		t.Fatal("bundled vanilla lever texture is missing")
	}
	state := inventory.LeverBlockState(inventory.LeverFaceFloor, 0, false)
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 2 && y == 2 && z == 2 {
			return state
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	if len(mesh.Vertices) == 0 {
		t.Fatal("lever produced no world geometry")
	}
	minX, minY, minZ := float32(10), float32(10), float32(10)
	maxX, maxY, maxZ := float32(-10), float32(-10), float32(-10)
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.ItemLever {
			t.Errorf("lever mesh used texture ID %d, want %d", vertex.BlockID, inventory.ItemLever)
		}
		if vertex.X < minX {
			minX = vertex.X
		}
		if vertex.Y < minY {
			minY = vertex.Y
		}
		if vertex.Z < minZ {
			minZ = vertex.Z
		}
		if vertex.X > maxX {
			maxX = vertex.X
		}
		if vertex.Y > maxY {
			maxY = vertex.Y
		}
		if vertex.Z > maxZ {
			maxZ = vertex.Z
		}
	}
	if minX < 2.24 || maxX > 2.76 || minZ < 2.24 || maxZ > 2.76 || minY < 1.99 || maxY > 2.76 {
		t.Fatalf("lever mesh bounds = X[%g,%g] Y[%g,%g] Z[%g,%g], expected partial-block geometry", minX, maxX, minY, maxY, minZ, maxZ)
	}
}
