package render

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func FuzzBuildSectionMeshArbitraryBlockState(f *testing.F) {
	for _, seed := range []int32{
		0, 1, 7, -1, math.MinInt32, math.MaxInt32,
		inventory.ItemSmallDripleaf, inventory.SmallDripleafStateBase + 15,
		inventory.CakeBlockStateBase + 6, inventory.BeehiveStateBase + 47,
		inventory.TurtleEggTextureBase + 2, inventory.ChorusFlowerStateBase + 5,
		inventory.FarmlandStateBase + 7, inventory.WaterFluidStateBase + 15,
	} {
		f.Add(seed, uint8(0x2d))
	}
	f.Fuzz(func(t *testing.T, centerState int32, neighborMask uint8) {
		originX, originY, originZ := int32(-16), int32(-64), int32(32)
		centerX, centerY, centerZ := originX+8, originY+8, originZ+8
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == centerX && y == centerY && z == centerZ {
				return centerState
			}
			for index, offset := range NeighborOffsets {
				if x == centerX+offset[0] && y == centerY+offset[1] && z == centerZ+offset[2] && neighborMask&(1<<index) != 0 {
					return inventory.ItemStone
				}
			}
			return inventory.ItemAir
		}, originX, originY, originZ)
		if mesh == nil {
			t.Fatal("mesh builder returned nil")
		}
		for index, vertex := range mesh.Vertices {
			for _, coordinate := range [...]float32{vertex.X, vertex.Y, vertex.Z, vertex.U, vertex.V, vertex.NormalX, vertex.NormalY, vertex.NormalZ, vertex.LightingMult} {
				if math.IsNaN(float64(coordinate)) || math.IsInf(float64(coordinate), 0) {
					t.Fatalf("vertex %d contains non-finite coordinate/value: %+v", index, vertex)
				}
			}
		}
		for index, vertexIndex := range mesh.Indices {
			if uint64(vertexIndex) >= uint64(len(mesh.Vertices)) {
				t.Fatalf("index %d references vertex %d in mesh with %d vertices", index, vertexIndex, len(mesh.Vertices))
			}
		}
	})
}
