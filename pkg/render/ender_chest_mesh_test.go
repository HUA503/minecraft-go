package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestEnderChestBuildsRotatedBodyLidAndLockMesh(t *testing.T) {
	for facing := 0; facing < 4; facing++ {
		state := inventory.EnderChestBlockState(facing, false)
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return 0
		}, 0, 0, 0)
		if got, want := len(mesh.Vertices), 44; got != want {
			t.Fatalf("facing=%d vertices=%d, want %d for chest body, lid, and lock", facing, got, want)
		}
		bodyFaces, lidFaces, lockFaces := 0, 0, 0
		lockOnExpectedSide := true
		for _, vertex := range mesh.Vertices {
			if vertex.X < -1e-5 || vertex.X > 1+1e-5 || vertex.Y < -1e-5 || vertex.Y > 14.0/16+1e-5 || vertex.Z < -1e-5 || vertex.Z > 1+1e-5 {
				t.Fatalf("facing=%d vertex outside model bounds: %+v", facing, vertex)
			}
			switch {
			case vertex.BlockID >= enderChestModelTextureID(0, 0) && vertex.BlockID < enderChestModelTextureID(1, 0):
				bodyFaces++
			case vertex.BlockID >= enderChestModelTextureID(1, 0) && vertex.BlockID < enderChestModelTextureID(2, 0):
				lidFaces++
			case vertex.BlockID == enderChestModelTextureID(2, 0):
				lockFaces++
				switch facing {
				case inventory.EnderChestFacingNorth:
					lockOnExpectedSide = lockOnExpectedSide && vertex.Z <= 1e-5
				case inventory.EnderChestFacingEast:
					lockOnExpectedSide = lockOnExpectedSide && vertex.X >= 1-1e-5
				case inventory.EnderChestFacingSouth:
					lockOnExpectedSide = lockOnExpectedSide && vertex.Z >= 1-1e-5
				case inventory.EnderChestFacingWest:
					lockOnExpectedSide = lockOnExpectedSide && vertex.X <= 1e-5
				}
			default:
				t.Fatalf("facing=%d vertex uses unexpected texture id %d", facing, vertex.BlockID)
			}
		}
		if bodyFaces != 20 || lidFaces != 20 || lockFaces != 4 {
			t.Fatalf("facing=%d face vertex counts body/lid/lock=%d/%d/%d", facing, bodyFaces, lidFaces, lockFaces)
		}
		if !lockOnExpectedSide {
			t.Fatalf("facing=%d lock is on the wrong side", facing)
		}
	}
}

func TestEnderChestWorldTexturesUseAllModelUVRegions(t *testing.T) {
	for part := 0; part < 2; part++ {
		for face := 0; face < 6; face++ {
			texture := Textures[enderChestModelTextureID(part, face)]
			if texture == nil {
				t.Fatalf("part=%d face=%d has no model texture", part, face)
			}
			if texture.Top == (BlockTexture{}) {
				t.Fatalf("part=%d face=%d texture crop is empty", part, face)
			}
		}
	}
}
