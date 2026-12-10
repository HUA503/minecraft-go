package inventory

import "testing"

func TestSculkVeinCatalogStatesAndNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemSculkVein)
	if !ok || definition.Name != "minecraft:sculk_vein" || definition.Category != CreativeNatural {
		t.Fatalf("sculk vein definition = %+v, found=%v", definition, ok)
	}
	if got := ExtendedBlockItemTextureName(ItemSculkVein); got != "sculk_vein" {
		t.Fatalf("sculk vein item texture = %q", got)
	}
	if !IsPlaceableBlock(ItemSculkVein) || GetMaxStackSize(ItemSculkVein) != 64 {
		t.Fatal("sculk vein should be a stackable placeable Natural item")
	}
	matches := SearchCreativeCatalog(CreativeNatural, "minecraft:sculk_vein")
	if len(matches) != 1 || matches[0].ID != ItemSculkVein {
		t.Fatalf("sculk vein creative search = %#v", matches)
	}

	for faces := uint8(1); faces <= 0x3f; faces++ {
		for _, wet := range []bool{false, true} {
			state := SculkVeinBlockState(faces, wet)
			gotFaces, gotWet, valid := SculkVeinStateProperties(state)
			boxes, boxesOK := SculkVeinModelBoxes(state)
			if !valid || !boxesOK || gotFaces != faces || gotWet != wet || len(boxes) != bitCount(faces) {
				t.Errorf("faces=%06b wet=%v decoded=(%06b,%v,%v), boxes=%d/%v", faces, wet, gotFaces, gotWet, valid, len(boxes), boxesOK)
			}
			if BlockItemForState(state) != ItemSculkVein {
				t.Errorf("state %d does not retain sculk vein identity", state)
			}
			name, props, encodable := BlockStateNBT(state)
			if !encodable || name != "minecraft:sculk_vein" {
				t.Fatalf("state %d NBT = %s %v, encodable=%v", state, name, props, encodable)
			}
			decoded, decodable := BlockStateFromNBT(name, props)
			if !decodable || decoded != state {
				t.Errorf("state %d NBT round-trip = %d/%v, props=%v", state, decoded, decodable, props)
			}
		}
	}
	if SculkVeinBlockState(0, false) != 0 || SculkVeinBlockState(0x80, false) != 0 {
		t.Fatal("invalid sculk vein face masks must not produce block states")
	}
	if _, valid := BlockStateFromNBT("minecraft:sculk_vein", map[string]string{"waterlogged": "false"}); valid {
		t.Fatal("sculk vein with no attached face was accepted")
	}
}
