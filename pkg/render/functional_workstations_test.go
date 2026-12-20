package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestFunctionalWorkstationCatalogUsesBundledBlockTextures(t *testing.T) {
	for _, itemID := range []int32{
		inventory.ItemStonecutter,
		inventory.ItemCartographyTable,
		inventory.ItemFletchingTable,
		inventory.ItemSmithingTable,
		inventory.ItemEnchantingTable,
		inventory.ItemBrewingStand,
		inventory.ItemGrindstone,
		inventory.ItemAnvil,
		inventory.ItemChippedAnvil,
		inventory.ItemDamagedAnvil,
		inventory.ItemCauldron,
	} {
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			t.Fatalf("missing workstation block definition for item %d", itemID)
		}
		for _, textureName := range []string{definition.TextureTop, definition.TextureBottom, definition.TextureSide, definition.TextureItem} {
			if _, ok := GetOfficialTexture("block", textureName); !ok {
				t.Errorf("workstation %s references missing bundled texture %q", definition.Name, textureName)
			}
		}
		if got := GetOfficialItemTextureName(itemID); got != definition.TextureItem {
			t.Errorf("workstation %s item texture = %q, want %q", definition.Name, got, definition.TextureItem)
		}
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("workstation %s has no inventory icon", definition.Name)
		}
	}
}

func TestEmptyCauldronRendersHollowFivePartShell(t *testing.T) {
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return inventory.ItemCauldron
		}
		return 0
	}, 0, 0, 0)
	if len(mesh.Vertices) == 0 {
		t.Fatal("empty cauldron produced no geometry")
	}
	seen := map[int32]bool{}
	for _, vertex := range mesh.Vertices {
		seen[vertex.BlockID] = true
	}
	for _, textureID := range []int32{inventory.CauldronOuterTextureID, inventory.CauldronInnerTextureID, inventory.CauldronBottomTextureID} {
		if !seen[textureID] || Textures[textureID] == nil {
			t.Errorf("cauldron texture %d missing from mesh or atlas", textureID)
		}
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemCauldron); !ok {
		t.Fatal("cauldron has no creative sprite")
	}
}

func TestFilledCauldronRendersFluidSurface(t *testing.T) {
	for _, tc := range []struct {
		name    string
		kind    int
		level   int
		texture int32
	}{
		{"water", inventory.CauldronWater, 2, inventory.CauldronWaterTextureID},
		{"powder-snow", inventory.CauldronPowderSnow, 1, inventory.CauldronSnowTextureID},
		{"lava", inventory.CauldronLava, 0, inventory.CauldronLavaTextureID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := inventory.CauldronBlockState(tc.kind, tc.level)
			mesh := BuildSectionMesh(func(x, y, z int32) int32 {
				if x == 0 && y == 0 && z == 0 {
					return state
				}
				return 0
			}, 0, 0, 0)
			found := false
			for _, vertex := range mesh.Vertices {
				if vertex.BlockID == tc.texture && vertex.FaceIndex == 2 {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("filled cauldron has no %s surface", tc.name)
			}
		})
	}
}

func TestGrindstoneRendersFiveVanillaModelElementsInAllStates(t *testing.T) {
	for face := inventory.GrindstoneFaceFloor; face <= inventory.GrindstoneFaceCeiling; face++ {
		for facing := inventory.GrindstoneFacingNorth; facing <= inventory.GrindstoneFacingWest; facing++ {
			state := inventory.GrindstoneBlockState(face, facing)
			mesh := BuildSectionMesh(func(x, y, z int32) int32 {
				if x == 0 && y == 0 && z == 0 {
					return state
				}
				return 0
			}, 0, 0, 0)
			if len(mesh.Vertices) != 5*6*4 {
				t.Fatalf("face=%d facing=%d produced %d vertices, want five six-sided model elements", face, facing, len(mesh.Vertices))
			}
			for _, vertex := range mesh.Vertices {
				if vertex.X < 0 || vertex.X > 1 || vertex.Y < 0 || vertex.Y > 1 || vertex.Z < 0 || vertex.Z > 1 {
					t.Fatalf("face=%d facing=%d vertex escaped block bounds: %+v", face, facing, vertex)
				}
				if vertex.BlockID != inventory.GrindstoneLegTextureID && vertex.BlockID != inventory.GrindstonePivotTextureID && (vertex.BlockID < inventory.GrindstoneWheelTextureID || vertex.BlockID > inventory.GrindstoneWheelTextureID+11) {
					t.Fatalf("grindstone model references unexpected texture ID %d", vertex.BlockID)
				}
			}
		}
	}
	for _, textureID := range []int32{inventory.GrindstoneLegTextureID, inventory.GrindstonePivotTextureID, inventory.GrindstoneWheelTextureID, inventory.GrindstoneWheelTextureID + 11} {
		if Textures[textureID] == nil {
			t.Errorf("grindstone model texture ID %d was not initialized", textureID)
		}
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemGrindstone); !ok {
		t.Fatal("grindstone has no usable creative inventory sprite")
	}
}

func TestAnvilVariantsRenderTheirStateModel(t *testing.T) {
	for itemID := inventory.ItemAnvil; itemID <= inventory.ItemDamagedAnvil; itemID++ {
		for facing := 0; facing < 4; facing++ {
			state := inventory.AnvilBlockState(itemID, facing)
			mesh := BuildSectionMesh(func(x, y, z int32) int32 {
				if x == 0 && y == 0 && z == 0 {
					return state
				}
				return 0
			}, 0, 0, 0)
			if len(mesh.Vertices) != 21*4 {
				t.Fatalf("item=%d facing=%d vertices=%d, want 84 for 21 vanilla faces", itemID, facing, len(mesh.Vertices))
			}
			for _, vertex := range mesh.Vertices {
				if vertex.BlockID != itemID {
					t.Fatalf("item=%d mesh references texture ID %d", itemID, vertex.BlockID)
				}
				if vertex.U < 0 || vertex.U > 1 || vertex.V < 0 || vertex.V > 1 {
					t.Fatalf("anvil UV escaped the texture: %+v", vertex)
				}
				if vertex.X < 0 || vertex.X > 1 || vertex.Y < 0 || vertex.Y > 1 || vertex.Z < 0 || vertex.Z > 1 {
					t.Fatalf("anvil vertex escaped block bounds: %+v", vertex)
				}
			}
		}
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("anvil variant %d has no creative sprite", itemID)
		}
	}
}
