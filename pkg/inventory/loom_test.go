package inventory

import "testing"

func TestLoomIsPlaceableAndCraftableFromAnyPlanks(t *testing.T) {
	definition, ok := ExtendedBlockByName("minecraft:loom")
	if !ok || definition.RuntimeID != ItemLoom || definition.Category != CreativeFunctional || !IsPlaceableBlock(ItemLoom) {
		t.Fatalf("loom definition=%+v found=%t placeable=%t", definition, ok, IsPlaceableBlock(ItemLoom))
	}
	found := false
	for _, item := range CreativeCatalog(CreativeFunctional) {
		if item.ID == ItemLoom && item.Name == "织布机" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("loom is absent from the Functional creative tab")
	}
	planks := func(name string) int32 {
		for _, item := range CreativeCatalog(CreativeAll) {
			if creativeItemRegistryName(item.ID) == name {
				return item.ID
			}
		}
		t.Fatalf("missing test plank item %s", name)
		return 0
	}
	grid := []int32{
		ItemAir, ItemString, ItemAir,
		ItemAir, ItemString, ItemAir,
		planks("minecraft:cherry_planks"), ItemOakPlanks, planks("minecraft:bamboo_planks"),
	}
	output, matched := NewCraftingManager().MatchCrafting(grid, 3)
	if !matched || output.ItemID != ItemLoom || output.Count != 1 {
		t.Fatalf("loom recipe output=%+v matched=%t", output, matched)
	}
	for facing := LoomFacingNorth; facing <= LoomFacingWest; facing++ {
		state := LoomBlockState(facing)
		gotFacing, valid := LoomStateProperties(state)
		name, props, encoded := BlockStateNBT(state)
		restored, decoded := BlockStateFromNBT(name, props)
		if !valid || gotFacing != facing || BlockItemForState(state) != ItemLoom || !encoded || !decoded || restored != state {
			t.Fatalf("loom facing %d state round trip = %d,%t %s %v -> %d,%t", facing, gotFacing, valid, name, props, restored, decoded)
		}
	}
}
