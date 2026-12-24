package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestPistonTexturesFollowAllSixBlockFacings(t *testing.T) {
	worldFaces := [...]inventory.PistonFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	for _, itemID := range []int32{inventory.ItemPiston, inventory.ItemStickyPiston} {
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			t.Fatalf("missing piston definition for %d", itemID)
		}
		for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
			state := inventory.PistonBlockState(itemID, facing)
			for face := 0; face < 6; face++ {
				texture, found := blockTextureFace(state, face)
				if !found || texture == nil {
					t.Fatalf("missing texture for piston=%d facing=%d face=%d", itemID, facing, face)
				}
				name := "piston_side"
				if worldFaces[face] == facing {
					name = definition.TextureTop
				} else if worldFaces[face] == oppositePistonFacing(facing) {
					name = definition.TextureBottom
				}
				want, ok := GetOfficialTexture("block", name)
				if !ok || *texture != BlockTexture(want) {
					t.Errorf("piston=%d facing=%d face=%d texture mismatch for %s", itemID, facing, face, name)
				}
			}
			for _, extendedState := range []int32{inventory.PistonBlockStateExtended(itemID, facing, true)} {
				if _, found := blockTextureFace(extendedState, 2); !found {
					t.Errorf("missing extended piston texture for item=%d facing=%d", itemID, facing)
				}
			}
			headState := inventory.PistonHeadBlockState(facing, itemID == inventory.ItemStickyPiston, false)
			for face := 0; face < 6; face++ {
				if texture, found := blockTextureFace(headState, face); !found || texture == nil {
					t.Errorf("missing head texture for item=%d facing=%d face=%d", itemID, facing, face)
				}
			}
		}
	}
}

func TestPistonBaseMeshDoesNotDuplicateStoredHead(t *testing.T) {
	mesh := &Mesh{}
	base := inventory.PistonBlockStateExtended(inventory.ItemStickyPiston, inventory.PistonFacingEast, true)
	getBlock := func(int32, int32, int32) int32 { return inventory.ItemAir }
	isOpaque := func(state int32) bool { return state != inventory.ItemAir }
	addPistonBlockMesh(mesh, 10, 64, 10, base, getBlock, isOpaque)
	headState := inventory.PistonHeadBlockState(inventory.PistonFacingEast, true, false)
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID == headState {
			t.Fatal("piston base mesh duplicated the separately stored head block")
		}
	}

	mesh.Vertices = mesh.Vertices[:0]
	addPistonHeadMesh(mesh, 11, 64, 10, headState, getBlock, isOpaque)
	foundHeadTexture := false
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID == headState {
			foundHeadTexture = true
			break
		}
	}
	if !foundHeadTexture {
		t.Fatal("stored piston-head block did not produce directional mesh vertices")
	}
}
