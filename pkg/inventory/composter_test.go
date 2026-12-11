package inventory

import "testing"

func TestComposterStatesDefinitionAndCompostTiers(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemComposter)
	if !ok || definition.Name != "minecraft:composter" || definition.Category != CreativeFunctional || definition.DropRuntimeID != ItemComposter {
		t.Fatalf("composter definition=%+v valid=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemComposter) {
		t.Fatal("composter missing from the placeable item catalog")
	}
	for level := 0; level <= 8; level++ {
		state := ComposterBlockState(level)
		got, valid := ComposterStateProperties(state)
		if !valid || got != level || BlockItemForState(state) != ItemComposter {
			t.Fatalf("level %d decoded as (%d,%v), block item %d", level, got, valid, BlockItemForState(state))
		}
		name, props, valid := BlockStateNBT(state)
		if !valid || name != "minecraft:composter" {
			t.Fatalf("state %d NBT=(%q,%v,%v)", state, name, props, valid)
		}
		if restored, valid := BlockStateFromNBT(name, props); !valid || restored != state {
			t.Fatalf("level %d NBT roundtrip=(%d,%v)", level, restored, valid)
		}
	}
	if ComposterBlockState(9) != 0 || IsComposterState(ComposterStateBase+9) {
		t.Fatal("invalid composter level encoded as a valid state")
	}
	for _, tc := range []struct {
		item int32
		want int
	}{{ItemWheatSeeds, 30}, {6, 30}, {ItemSugarCane, 50}, {ItemDandelion, 65}, {ItemBread, 85}, {ItemPumpkinPie, 100}, {ItemBamboo, 0}, {32, 0}, {ItemStone, 0}} {
		if got := ComposterItemChancePercent(tc.item); got != tc.want {
			t.Errorf("item %d compost chance=%d, want %d", tc.item, got, tc.want)
		}
	}
}

func TestComposterStatePropertiesRejectInvalidNBT(t *testing.T) {
	for _, props := range []map[string]string{{"level": "9"}, {"level": "nope"}, {"facing": "north"}} {
		if _, ok := BlockStateFromNBT("minecraft:composter", props); ok {
			t.Errorf("accepted invalid composter properties %v", props)
		}
	}
}

func TestComposterCraftsFromEachWoodSlabFamily(t *testing.T) {
	manager := NewCraftingManager()
	for _, slab := range append([]woodSlabDefinition{{ItemID: ItemOakSlab, PlankBlock: "minecraft:oak_planks"}}, woodSlabDefinitions[:]...) {
		grid := []int32{slab.ItemID, slab.ItemID, slab.ItemID, slab.ItemID, ItemAir, slab.ItemID, slab.ItemID, ItemAir, slab.ItemID}
		got, ok := manager.MatchCrafting(grid, 3)
		if !ok || got != (ItemStack{ItemID: ItemComposter, Count: 1}) {
			t.Errorf("slab %d recipe=(%+v,%v)", slab.ItemID, got, ok)
		}
	}
}
