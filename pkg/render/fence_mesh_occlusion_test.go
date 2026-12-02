package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestOpaqueNeighborDoesNotCullFencePostFaceInsideCell(t *testing.T) {
	fenceID := inventory.FirstWoodFenceItem
	blocks := map[[3]int32]int32{
		{0, 0, 0}: fenceID,
		{1, 0, 0}: 1, // stone
		{0, 1, 0}: 1, // stone above the cell, below the fence post's top
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		return blocks[[3]int32{x, y, z}]
	}, 0, 0, 0)

	postFaceVisible := false
	boundaryRailFaceVisible := false
	postTopFaceVisible := false
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != fenceID {
			continue
		}
		if vertex.FaceIndex == 0 && vertex.X == 0.625 {
			postFaceVisible = true
		}
		if vertex.FaceIndex == 0 && vertex.X == 1 {
			boundaryRailFaceVisible = true
		}
		if vertex.FaceIndex == 2 && vertex.Y == 1.5 {
			postTopFaceVisible = true
		}
	}
	if !postFaceVisible {
		t.Fatal("adjacent stone incorrectly removed the fence post's inward-facing side")
	}
	if boundaryRailFaceVisible {
		t.Fatal("fence rail face remained visible through the adjacent opaque stone")
	}
	if !postTopFaceVisible {
		t.Fatal("stone above the cell incorrectly removed the fence post's top face above the neighbor volume")
	}
}
