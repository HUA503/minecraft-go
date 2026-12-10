package inventory

import "testing"

func TestBeeNestAndBeehiveStatesAndCreativeTabs(t *testing.T) {
	for _, itemID := range []int32{ItemBeeNest, ItemBeehive} {
		for facing := 0; facing < 4; facing++ {
			for honey := 0; honey <= 5; honey++ {
				state := BeeHiveBlockState(itemID, facing, honey)
				gotItem, gotFacing, gotHoney, ok := BeeHiveStateProperties(state)
				if !ok || gotItem != itemID || gotFacing != facing || gotHoney != honey || BlockItemForState(state) != itemID {
					t.Fatalf("state (%d,%d,%d) = (%d,%d,%d,%t)", itemID, facing, honey, gotItem, gotFacing, gotHoney, ok)
				}
				name, props, ok := BlockStateNBT(state)
				wantName, _ := ItemRegistryName(itemID)
				if !ok || name != wantName || props["facing"] != [...]string{"north", "east", "south", "west"}[facing] || props["honey_level"] != string(rune('0'+honey)) {
					t.Fatalf("state NBT for %d = %q %v ok=%t", state, name, props, ok)
				}
				decoded, ok := BlockStateFromNBT(name, props)
				if !ok || decoded != state {
					t.Fatalf("NBT round trip for %d = %d ok=%t", state, decoded, ok)
				}
			}
		}
	}
	for _, test := range []struct {
		id       int32
		name     string
		category CreativeCategory
	}{
		{ItemBeeNest, "minecraft:bee_nest", CreativeNatural},
		{ItemBeehive, "minecraft:beehive", CreativeFunctional},
	} {
		definition, ok := ExtendedBlockByID(test.id)
		if !ok || definition.Name != test.name || definition.Category != test.category || !IsPlaceableBlock(test.id) {
			t.Errorf("block definition for %s = %+v, ok=%t", test.name, definition, ok)
		}
		catalog := CreativeCatalog(test.category)
		found := false
		for _, item := range catalog {
			if creativeItemRegistryName(item.ID) == test.name && item.ID == test.id {
				found = true
			}
		}
		if !found {
			t.Errorf("%s missing from category %d", test.name, test.category)
		}
	}
}
