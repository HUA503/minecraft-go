package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestWoodSignStatesRenderAsBoardsRatherThanCubes(t *testing.T) {
	for wood := 0; wood < 13; wood++ {
		itemID := inventory.FirstSignItem + int32(wood*2)
		for _, test := range []struct {
			name  string
			state int32
			verts int
		}{
			{"standing", inventory.SignBlockState(itemID, 3, 0, false, false), 32},
			{"standing-waterlogged", inventory.SignBlockState(itemID, 3, 0, false, true), 32},
			{"wall", inventory.SignBlockState(itemID, 0, inventory.SignFacingEast, true, false), 8},
			{"wall-waterlogged", inventory.SignBlockState(itemID, 0, inventory.SignFacingEast, true, true), 8},
		} {
			t.Run(inventory.CreativeItemDisplayName(itemID)+"/"+test.name, func(t *testing.T) {
				if Textures[test.state] == nil {
					t.Fatalf("sign block texture state %d is missing", test.state)
				}
				mesh := BuildSectionMesh(func(x, y, z int32) int32 {
					if x == 0 && y == 0 && z == 0 {
						return test.state
					}
					return 0
				}, 0, 0, 0)
				if len(mesh.Vertices) != test.verts {
					t.Fatalf("mesh vertices=%d, want %d", len(mesh.Vertices), test.verts)
				}
				if mesh.Vertices[0].NormalX == mesh.Vertices[4].NormalX && mesh.Vertices[0].NormalZ == mesh.Vertices[4].NormalZ {
					t.Fatal("front and back sign faces have the same normal")
				}
				for index, vertex := range mesh.Vertices {
					if vertex.X < 0 || vertex.X > 1 || vertex.Y < 0 || vertex.Y > 1 || vertex.Z < 0 || vertex.Z > 1 {
						t.Errorf("vertex %d is outside block bounds: %+v", index, vertex)
					}
				}
			})
		}
		hangingID := itemID + 1
		for _, attached := range []bool{false, true} {
			state := inventory.HangingSignBlockState(hangingID, 5, attached, false)
			if Textures[state] == nil {
				t.Fatalf("hanging sign texture state %d is missing", state)
			}
			mesh := BuildSectionMesh(func(x, y, z int32) int32 {
				if x == 0 && y == 0 && z == 0 {
					return state
				}
				return 0
			}, 0, 0, 0)
			wantVerts := 40
			if len(mesh.Vertices) != wantVerts {
				t.Errorf("hanging sign attached=%v vertices=%d, want %d", attached, len(mesh.Vertices), wantVerts)
			}
			for _, vertex := range mesh.Vertices[8:] {
				if vertex.BlockID != inventory.ItemIronChain {
					t.Errorf("hanging-sign chain uses texture block %d, want iron chain %d", vertex.BlockID, inventory.ItemIronChain)
					break
				}
			}
		}
		wallState := inventory.WallHangingSignBlockState(hangingID, inventory.SignFacingNorth, false)
		if Textures[wallState] == nil {
			t.Fatalf("wall hanging sign texture state %d is missing", wallState)
		}
		wallMesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return wallState
			}
			return 0
		}, 0, 0, 0)
		if len(wallMesh.Vertices) != 56 {
			t.Fatalf("wall hanging sign vertices=%d, want board plus two brackets (56)", len(wallMesh.Vertices))
		}
		wantPlanks := inventory.HangingSignPlanksBlock(hangingID)
		for _, vertex := range wallMesh.Vertices[8:] {
			if vertex.BlockID != wantPlanks {
				t.Fatalf("wall hanging sign bracket uses texture block %d, want %d", vertex.BlockID, wantPlanks)
			}
		}
	}
}
