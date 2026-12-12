package inventory

import "testing"

func TestLightningRodCatalogFacingAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemLightningRod)
	if !ok || definition.Name != "minecraft:lightning_rod" || definition.TextureItem != "lightning_rod" || definition.Category != CreativeFunctional || definition.DropRuntimeID != ItemLightningRod {
		t.Fatalf("lightning rod definition=%+v, present=%v", definition, ok)
	}
	matches := SearchCreativeCatalog(CreativeFunctional, "minecraft:lightning_rod")
	if len(matches) != 1 || matches[0].ID != ItemLightningRod {
		t.Fatalf("lightning rod creative entries=%+v", matches)
	}
	wantFaces := [6][3]int32{{0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1}, {-1, 0, 0}, {1, 0, 0}}
	for facing := 0; facing < 6; facing++ {
		for _, powered := range []bool{false, true} {
			for _, waterlogged := range []bool{false, true} {
				state, stateOK := LightningRodBlockState(facing, powered, waterlogged)
				wantTexture := ItemLightningRod
				if powered {
					wantTexture = LightningRodPoweredTextureID
				}
				gotFacing, gotPowered, gotWaterlogged, propertiesOK := LightningRodStateProperties(state)
				boxes, boxesOK := LightningRodModelBoxes(state)
				if !stateOK || !propertiesOK || gotFacing != facing || gotPowered != powered || gotWaterlogged != waterlogged || !boxesOK || len(boxes) != 2 || BlockItemForState(state) != ItemLightningRod || BlockTextureForState(state) != wantTexture {
					t.Errorf("facing=%d powered=%v waterlogged=%v state=%d props=(%d,%v,%v,%v) boxes=%v", facing, powered, waterlogged, state, gotFacing, gotPowered, gotWaterlogged, propertiesOK, boxesOK)
				}
				name, props, encoded := BlockStateNBT(state)
				decoded, decodedOK := BlockStateFromNBT(name, props)
				if !encoded || name != "minecraft:lightning_rod" || !decodedOK || decoded != state {
					t.Errorf("state %d NBT round trip=(%q,%v,%d,%v), properties=%v", state, name, encoded, decoded, decodedOK, props)
				}
				for _, box := range boxes {
					if box.MinX < 0 || box.MinY < 0 || box.MinZ < 0 || box.MaxX > 1 || box.MaxY > 1 || box.MaxZ > 1 || box.MinX >= box.MaxX || box.MinY >= box.MaxY || box.MinZ >= box.MaxZ {
						t.Errorf("state %d has invalid model box %+v", state, box)
					}
				}
				if !powered && !waterlogged {
					placed, placedOK := LightningRodPlacementState(ItemLightningRod, wantFaces[facing][0], wantFaces[facing][1], wantFaces[facing][2])
					if !placedOK || placed != state {
						t.Errorf("facing %d placement=(%d,%v), want state %d", facing, placed, placedOK, state)
					}
				}
			}
		}
	}
	if _, ok := LightningRodPlacementState(ItemCopperChain, 0, 1, 0); ok {
		t.Fatal("non-rod item produced a lightning rod placement state")
	}
}
