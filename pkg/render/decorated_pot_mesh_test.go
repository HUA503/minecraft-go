package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestDecoratedPotBuildsInsetPotMesh(t *testing.T) {
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 8 && y == 8 && z == 8 {
			return inventory.ItemDecoratedPot
		}
		return 0
	}, 0, 0, 0)
	if len(mesh.Vertices) < 8 || len(mesh.Indices) < 36 {
		t.Fatalf("decorated pot mesh has %d vertices/%d indices", len(mesh.Vertices), len(mesh.Indices))
	}
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.ItemDecoratedPot {
			t.Fatalf("decorated pot vertex texture ID=%d", vertex.BlockID)
		}
		if vertex.X < 8+1.0/16-0.001 || vertex.X > 8+15.0/16+0.001 || vertex.Z < 8+1.0/16-0.001 || vertex.Z > 8+15.0/16+0.001 {
			t.Fatalf("decorated pot mesh outside inset footprint: %+v", vertex)
		}
	}
}
