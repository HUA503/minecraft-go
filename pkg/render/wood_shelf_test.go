package render

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestJava263WoodShelfItemsHaveOfficialTextures(t *testing.T) {
	for _, shelf := range inventory.WoodShelfItemDefinitions() {
		definition, ok := inventory.ExtendedBlockByID(shelf)
		if !ok {
			t.Fatalf("missing shelf block definition for %d", shelf)
		}
		if _, ok := GetOfficialTexture("block", definition.TextureItem); !ok {
			t.Errorf("missing bundled vanilla texture %q for %s", definition.TextureItem, definition.Name)
		}
		if _, ok := GetOfficialItemSprite(shelf); !ok {
			t.Errorf("shelf %s has no creative inventory sprite", definition.Name)
		}
	}
}

func TestWoodShelfSectionMeshUsesOpenRackGeometry(t *testing.T) {
	state := inventory.WoodShelfStateBase + (inventory.FirstWoodShelfItem-inventory.FirstWoodShelfItem)*4 + inventory.WoodShelfFacingNorth
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 2 && y == 3 && z == 4 {
			return state
		}
		return 0
	}, 0, 0, 0)
	if len(mesh.Vertices) != 3*6*4+4 {
		t.Fatalf("shelf mesh has %d vertices, want 72 for the body plus 4 for the front panel", len(mesh.Vertices))
	}
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.FirstWoodShelfItem {
			t.Fatalf("shelf mesh texture block ID=%d", vertex.BlockID)
		}
		if vertex.X < 2 || vertex.X > 3 || vertex.Y < 3 || vertex.Y > 4 || vertex.Z < 4 || vertex.Z > 5 {
			t.Fatalf("shelf mesh vertex outside its block: %+v", vertex)
		}
	}
}

func TestWoodShelfPoweredPanelUsesVanillaAtlasRegionsAndFacing(t *testing.T) {
	for facing := inventory.WoodShelfFacingNorth; facing <= inventory.WoodShelfFacingWest; facing++ {
		for _, tc := range []struct {
			name    string
			powered bool
			left    bool
			right   bool
			wantUV  [4]float32
		}{
			{"unpowered", false, false, false, [4]float32{0, 2.0 / 16, 8.0 / 16, 6.0 / 16}},
			{"unconnected", true, false, false, [4]float32{8.0 / 16, 12.0 / 16, 1, 1}},
			{"left-end", true, false, true, [4]float32{0, 8.0 / 16, 8.0 / 16, 12.0 / 16}},
			{"center", true, true, true, [4]float32{0, 12.0 / 16, 8.0 / 16, 1}},
			{"right-end", true, true, false, [4]float32{8.0 / 16, 8.0 / 16, 1, 12.0 / 16}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				state := inventory.WoodShelfBlockState(inventory.FirstWoodShelfItem, facing, tc.powered)
				leftOffset, rightOffset := woodShelfTestSideOffsets(facing)
				neighbors := make(map[[3]int32]int32)
				for _, entry := range []struct {
					offset  [3]int32
					present bool
				}{{leftOffset, tc.left}, {rightOffset, tc.right}} {
					if entry.present {
						neighbors[entry.offset] = state
					}
				}
				getBlock := func(x, y, z int32) int32 { return neighbors[[3]int32{x, y, z}] }
				boxes, _ := inventory.WoodShelfModelBoxes(state)
				mesh := &Mesh{}
				addWoodShelfMesh(mesh, 0, 0, 0, state, boxes, getBlock, func(int32) bool { return false })
				panel := mesh.Vertices[len(mesh.Vertices)-4:]
				minU, maxU, minV, maxV := float32(1), float32(0), float32(1), float32(0)
				for _, vertex := range panel {
					minU, maxU = min(minU, vertex.U), max(maxU, vertex.U)
					minV, maxV = min(minV, vertex.V), max(maxV, vertex.V)
				}
				gotUV := [4]float32{minU, minV, maxU, maxV}
				for index := range gotUV {
					if math.Abs(float64(gotUV[index]-tc.wantUV[index])) > 1e-6 {
						t.Errorf("panel UV bounds=%v, want %v", gotUV, tc.wantUV)
						break
					}
				}
				for _, vertex := range panel {
					var frontDepth float32
					switch facing {
					case inventory.WoodShelfFacingNorth:
						frontDepth = vertex.Z
						if vertex.FaceIndex != 5 || math.Abs(float64(frontDepth-(13.0/16-1.0/1024))) > 1e-6 {
							t.Errorf("north panel vertex=%+v", vertex)
						}
					case inventory.WoodShelfFacingEast:
						frontDepth = vertex.X
						if vertex.FaceIndex != 0 || math.Abs(float64(frontDepth-(3.0/16+1.0/1024))) > 1e-6 {
							t.Errorf("east panel vertex=%+v", vertex)
						}
					case inventory.WoodShelfFacingSouth:
						frontDepth = vertex.Z
						if vertex.FaceIndex != 4 || math.Abs(float64(frontDepth-(3.0/16+1.0/1024))) > 1e-6 {
							t.Errorf("south panel vertex=%+v", vertex)
						}
					case inventory.WoodShelfFacingWest:
						frontDepth = vertex.X
						if vertex.FaceIndex != 1 || math.Abs(float64(frontDepth-(13.0/16-1.0/1024))) > 1e-6 {
							t.Errorf("west panel vertex=%+v", vertex)
						}
					}
				}
			})
		}
	}
}

func woodShelfTestSideOffsets(facing int) (left, right [3]int32) {
	switch facing {
	case inventory.WoodShelfFacingNorth:
		return [3]int32{1, 0, 0}, [3]int32{-1, 0, 0}
	case inventory.WoodShelfFacingSouth:
		return [3]int32{-1, 0, 0}, [3]int32{1, 0, 0}
	case inventory.WoodShelfFacingEast:
		return [3]int32{0, 0, 1}, [3]int32{0, 0, -1}
	default:
		return [3]int32{0, 0, -1}, [3]int32{0, 0, 1}
	}
}
