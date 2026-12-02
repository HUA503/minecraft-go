package inventory

import "testing"

func TestPointedDripstoneCatalogStatesAndShapes(t *testing.T) {
	item, ok := ExtendedBlockByID(ItemPointedDripstone)
	if !ok || item.Name != "minecraft:pointed_dripstone" || item.Category != CreativeNatural || !IsPlaceableBlock(ItemPointedDripstone) {
		t.Fatalf("pointed dripstone definition=%+v present=%v", item, ok)
	}
	matches := SearchCreativeCatalog(CreativeNatural, "minecraft:pointed_dripstone")
	if len(matches) != 1 || matches[0].ID != ItemPointedDripstone {
		t.Fatalf("Natural catalog pointed dripstone = %#v", matches)
	}
	for _, down := range []bool{false, true} {
		for thickness := DripstoneTip; thickness <= DripstoneBase; thickness++ {
			for _, wet := range []bool{false, true} {
				state := PointedDripstoneBlockState(down, thickness, wet)
				gotDown, gotThickness, gotWet, valid := PointedDripstoneStateProperties(state)
				if !valid || gotDown != down || gotThickness != thickness || gotWet != wet || BlockItemForState(state) != ItemPointedDripstone {
					t.Fatalf("state round trip (%t,%d,%t) = (%t,%d,%t,%t)", down, thickness, wet, gotDown, gotThickness, gotWet, valid)
				}
				boxes, hasShape := BlockCollisionBoxes(state)
				if !hasShape || len(boxes) != 1 || boxes[0].MaxX-boxes[0].MinX <= 0 || boxes[0].MaxX-boxes[0].MinX >= 1 {
					t.Fatalf("state %d shape=%+v present=%v", state, boxes, hasShape)
				}
			}
		}
	}
}

func TestPointedDripstoneNBTAndSegmentTextures(t *testing.T) {
	for _, down := range []bool{false, true} {
		for thickness := DripstoneTip; thickness <= DripstoneBase; thickness++ {
			state := PointedDripstoneBlockState(down, thickness, true)
			name, props, ok := BlockStateNBT(state)
			if !ok || name != "minecraft:pointed_dripstone" {
				t.Fatalf("NBT state %d = %s %v valid=%v", state, name, props, ok)
			}
			got, valid := BlockStateFromNBT(name, props)
			if !valid || got != state {
				t.Fatalf("NBT round trip state %d = (%d,%v), props=%v", state, got, valid, props)
			}
			if PointedDripstoneSegmentTexture(state) == "pointed_dripstone" {
				t.Fatalf("state %d did not resolve a segment texture", state)
			}
		}
	}
	if IsPointedDripstone(PointedDripstoneStateBase-1) || PointedDripstoneBlockState(false, 99, false) != 0 {
		t.Fatal("invalid pointed dripstone state was accepted")
	}
}
