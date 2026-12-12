package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestComparatorStateTexturesAndModelFacing(t *testing.T) {
	off, ok := GetOfficialTexture("block", "comparator")
	if !ok {
		t.Fatal("bundled comparator texture is unavailable")
	}
	on, ok := GetOfficialTexture("block", "comparator_on")
	if !ok {
		t.Fatal("bundled powered comparator texture is unavailable")
	}
	if got := inventory.BlockTextureForState(inventory.ComparatorBlockState(0, false, false, 0)); got != inventory.RedstoneComparatorTextureOff || Textures[got] == nil || Textures[got].Top != off {
		t.Fatalf("unpowered comparator texture ID = %d, want off texture ID %d", got, inventory.RedstoneComparatorTextureOff)
	}
	if got := inventory.BlockTextureForState(inventory.ComparatorBlockState(1, false, true, 0)); got != inventory.RedstoneComparatorTextureOn || Textures[got] == nil || Textures[got].Top != on {
		t.Fatalf("powered comparator texture ID = %d, want on texture ID %d", got, inventory.RedstoneComparatorTextureOn)
	}

	for facing := 0; facing < 4; facing++ {
		state := inventory.ComparatorBlockState(facing, false, false, 0)
		mesh := buildCircuitFixture(state)
		indicatorX, indicatorZ := float32(.4375), float32(.1875)
		for turn := 0; turn < facing; turn++ {
			indicatorX, indicatorZ = 1-indicatorZ, indicatorX
		}
		if !meshContainsPoint(mesh, indicatorX, .1875, indicatorZ) {
			t.Errorf("facing %d comparator front indicator missing at (%g,%g)", facing, indicatorX, indicatorZ)
		}
		// The texture's original northwest corner must follow the model.
		corner := [4][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 1}}[facing]
		if u, v, ok := meshUVAt(mesh, corner[0], .125, corner[1]); !ok || u != 0 || v != 0 {
			t.Errorf("facing %d comparator UV at rotated corner = (%g,%g), found=%t; want (0,0)", facing, u, v, ok)
		}
	}
}

func TestRedstoneLampLegacyIDsMapToOffAndOnTextures(t *testing.T) {
	off, ok := GetOfficialTexture("block", "redstone_lamp")
	if !ok {
		t.Fatal("bundled unlit redstone lamp texture is unavailable")
	}
	on, ok := GetOfficialTexture("block", "redstone_lamp_on")
	if !ok {
		t.Fatal("bundled lit redstone lamp texture is unavailable")
	}
	if Textures[123] == nil || Textures[123].Top != off {
		t.Fatal("legacy redstone lamp ID 123 does not use the unlit texture")
	}
	if Textures[124] == nil || Textures[124].Top != on {
		t.Fatal("legacy lit redstone lamp ID 124 does not use the lit texture")
	}
}

func buildCircuitFixture(state int32) *Mesh {
	return BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 3 && y == 4 && z == 3 {
			return state
		}
		return inventory.ItemAir
	}, 0, 0, 0)
}

func meshContainsPoint(mesh *Mesh, x, y, z float32) bool {
	for _, vertex := range mesh.Vertices {
		if vertex.FaceIndex == 2 && vertex.X == 3+x && vertex.Y == 4+y && vertex.Z == 3+z {
			return true
		}
	}
	return false
}

func meshUVAt(mesh *Mesh, x, y, z float32) (float32, float32, bool) {
	for _, vertex := range mesh.Vertices {
		if vertex.FaceIndex == 2 && vertex.X == 3+x && vertex.Y == 4+y && vertex.Z == 3+z {
			return vertex.U, vertex.V, true
		}
	}
	return 0, 0, false
}
