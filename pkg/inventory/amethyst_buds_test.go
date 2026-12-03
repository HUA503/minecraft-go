package inventory

import "testing"

func TestAmethystBudVariantsAreCataloguedWithRoundTrippableStates(t *testing.T) {
	want := []struct {
		id   int32
		name string
	}{
		{ItemSmallAmethystBud, "minecraft:small_amethyst_bud"},
		{ItemMediumAmethystBud, "minecraft:medium_amethyst_bud"},
		{ItemLargeAmethystBud, "minecraft:large_amethyst_bud"},
		{ItemAmethystCluster, "minecraft:amethyst_cluster"},
	}
	for _, variant := range want {
		definition, ok := ExtendedBlockByID(variant.id)
		if !ok || definition.Name != variant.name || definition.Category != CreativeNatural || !IsPlaceableBlock(variant.id) {
			t.Fatalf("amethyst definition for %s = %+v, present=%t", variant.name, definition, ok)
		}
		found := false
		for _, item := range CreativeCatalog(CreativeNatural) {
			if item.ID == variant.id && creativeItemRegistryName(item.ID) == variant.name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Natural creative tab is missing %s", variant.name)
		}
		for facing := AmethystBudDown; facing <= AmethystBudEast; facing++ {
			for _, wet := range []bool{false, true} {
				state := AmethystBudBlockState(variant.id, facing, wet)
				gotItem, gotFacing, gotWet, valid := AmethystBudStateProperties(state)
				if !valid || gotItem != variant.id || gotFacing != facing || gotWet != wet || BlockItemForState(state) != variant.id {
					t.Errorf("state properties for %s facing=%d waterlogged=%t = %d,%d,%t,%t", variant.name, facing, wet, gotItem, gotFacing, gotWet, valid)
				}
				name, properties, valid := BlockStateNBT(state)
				if !valid || name != variant.name {
					t.Fatalf("NBT state for %s: name=%q props=%v valid=%t", variant.name, name, properties, valid)
				}
				decoded, valid := BlockStateFromNBT(name, properties)
				if !valid || decoded != state {
					t.Errorf("NBT round trip for %s: got %d valid=%t, want %d", variant.name, decoded, valid, state)
				}
				if _, valid := AmethystBudModelBox(state); !valid {
					t.Errorf("model box missing for %s facing=%d", variant.name, facing)
				}
			}
		}
	}
}

func TestAmethystBudPlacementStateUsesClickedFace(t *testing.T) {
	tests := []struct {
		face [3]int32
		want AmethystBudFacing
	}{
		{[3]int32{0, -1, 0}, AmethystBudDown},
		{[3]int32{0, 1, 0}, AmethystBudUp},
		{[3]int32{0, 0, -1}, AmethystBudNorth},
		{[3]int32{0, 0, 1}, AmethystBudSouth},
		{[3]int32{-1, 0, 0}, AmethystBudWest},
		{[3]int32{1, 0, 0}, AmethystBudEast},
	}
	for _, test := range tests {
		state, ok := AmethystBudPlacementState(ItemSmallAmethystBud, test.face[0], test.face[1], test.face[2], true)
		_, facing, wet, valid := AmethystBudStateProperties(state)
		if !ok || !valid || facing != test.want || !wet {
			t.Errorf("placement face %v = state %d, facing=%d waterlogged=%t valid=%t", test.face, state, facing, wet, valid)
		}
	}
	if _, ok := AmethystBudPlacementState(ItemSmallAmethystBud, 1, 1, 0, false); ok {
		t.Fatal("non-axis-aligned placement face was accepted")
	}
}
