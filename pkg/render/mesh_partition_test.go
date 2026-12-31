package render

import (
	"reflect"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestPartitionMeshIndicesKeepsOpaqueBeforeTranslucentAndStable(t *testing.T) {
	mesh := &Mesh{
		Vertices: []Vertex{
			{BlockID: inventory.ItemStone},
			{BlockID: 8}, // Water
			{BlockID: inventory.ItemStone},
			{BlockID: 20}, // Glass
		},
		Indices: []uint32{0, 0, 0, 1, 1, 1, 2, 2, 2, 3, 3, 3},
	}
	partitionMeshIndices(mesh)
	if mesh.OpaqueIndexCount != 6 {
		t.Fatalf("opaque index count=%d, want 6", mesh.OpaqueIndexCount)
	}
	want := []uint32{0, 0, 0, 2, 2, 2, 1, 1, 1, 3, 3, 3}
	if !reflect.DeepEqual(mesh.Indices, want) {
		t.Fatalf("partitioned indices=%v, want stable partition %v", mesh.Indices, want)
	}
}

func TestPartitionMeshIndicesDoesNotCopyOpaqueOnlyMesh(t *testing.T) {
	mesh := &Mesh{
		Vertices: []Vertex{{BlockID: inventory.ItemStone}, {BlockID: inventory.ItemStone}, {BlockID: inventory.ItemStone}},
		Indices:  []uint32{0, 1, 2},
	}
	indicesStart := &mesh.Indices[0]
	partitionMeshIndices(mesh)
	if mesh.OpaqueIndexCount != len(mesh.Indices) {
		t.Fatalf("opaque index count=%d, want %d", mesh.OpaqueIndexCount, len(mesh.Indices))
	}
	if &mesh.Indices[0] != indicesStart {
		t.Fatal("opaque-only mesh indices were copied during partition")
	}
}

func TestBuildSectionMeshPartitionsMixedTerrainIntoRenderPasses(t *testing.T) {
	blocks := map[[3]int32]int32{
		{1, 1, 1}: inventory.ItemStone,
		{2, 1, 1}: 20, // Glass
		{3, 1, 1}: inventory.FluidBlockState(false, 0),
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 { return blocks[[3]int32{x, y, z}] }, 0, 0, 0)
	if mesh.OpaqueIndexCount == 0 || mesh.OpaqueIndexCount >= len(mesh.Indices) || mesh.OpaqueIndexCount%3 != 0 {
		t.Fatalf("mixed mesh opaque split=%d of %d indices", mesh.OpaqueIndexCount, len(mesh.Indices))
	}
	for i := 0; i+2 < len(mesh.Indices); i += 3 {
		vertex := mesh.Vertices[mesh.Indices[i]]
		translucent := IsTranslucentBlock(vertex.BlockID)
		if (i < mesh.OpaqueIndexCount) == translucent {
			t.Fatalf("triangle %d for block %d is in the wrong render pass", i/3, vertex.BlockID)
		}
	}
}
