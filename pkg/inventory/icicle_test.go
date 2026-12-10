package inventory

import "testing"

func TestIcicleCatalogStatesAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemIcicle)
	if !ok || definition.Name != "minecraft:icicle" || definition.Category != CreativeNatural || !IsPlaceableBlock(ItemIcicle) {
		t.Fatalf("icicle definition=%+v present=%v", definition, ok)
	}
	matches := SearchCreativeCatalog(CreativeNatural, "minecraft:icicle")
	if len(matches) != 1 || matches[0].ID != ItemIcicle {
		t.Fatalf("Natural catalog icicle = %#v", matches)
	}
	for _, down := range []bool{false, true} {
		for thickness := DripstoneTip; thickness <= DripstoneBase; thickness++ {
			for _, attached := range []bool{false, true} {
				state := IcicleBlockState(down, thickness, attached)
				gotDown, gotThickness, gotAttached, valid := IcicleStateProperties(state)
				if !valid || gotDown != down || gotThickness != thickness || gotAttached != attached || BlockItemForState(state) != ItemIcicle {
					t.Fatalf("state round trip (%t,%d,%t) = (%t,%d,%t,%t)", down, thickness, attached, gotDown, gotThickness, gotAttached, valid)
				}
				name, properties, valid := BlockStateNBT(state)
				if !valid || name != "minecraft:icicle" {
					t.Fatalf("NBT state %d = %q %v valid=%v", state, name, properties, valid)
				}
				decoded, valid := BlockStateFromNBT(name, properties)
				if !valid || decoded != state {
					t.Fatalf("NBT round trip %d = %d valid=%v", state, decoded, valid)
				}
				boxes, hasShape := BlockCollisionBoxes(state)
				if !hasShape || len(boxes) != 1 || boxes[0].MaxX-boxes[0].MinX <= 0 || boxes[0].MaxX-boxes[0].MinX >= 1 {
					t.Fatalf("state %d shape=%+v present=%v", state, boxes, hasShape)
				}
			}
		}
	}
	if IsIcicle(IcicleStateBase-1) || IcicleBlockState(false, PointedDripstoneThickness(5), false) != 0 {
		t.Fatal("invalid icicle state was accepted")
	}
}
