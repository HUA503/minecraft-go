package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestHopperUsesBundledTexturesAndPartialMesh(t *testing.T) {
	for _, name := range []string{"hopper_top", "hopper_outside", "hopper_inside"} {
		if _, ok := GetOfficialTexture("block", name); !ok {
			t.Errorf("missing bundled hopper texture %q", name)
		}
	}
	for facing := inventory.HopperFacingDown; facing <= inventory.HopperFacingEast; facing++ {
		state := inventory.HopperBlockState(facing, true)
		if textures := Textures[state]; textures == nil || textures.Top == (BlockTexture{}) || textures.Side == (BlockTexture{}) {
			t.Errorf("hopper facing %d has no block textures: %+v", facing, textures)
		}
	}
	state := inventory.HopperBlockState(inventory.HopperFacingDown, true)
	blocks := map[[3]int32]int32{{1, 1, 1}: state}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 { return blocks[[3]int32{x, y, z}] }, 0, 0, 0)
	if len(mesh.Vertices) == 24 {
		t.Fatal("hopper rendered as a full-cube mesh")
	}
	for _, vertex := range mesh.Vertices {
		if vertex.X < 1 || vertex.X > 2 || vertex.Y < 1 || vertex.Y > 2 || vertex.Z < 1 || vertex.Z > 2 {
			t.Fatalf("hopper mesh vertex outside its block: %+v", vertex)
		}
	}
}
