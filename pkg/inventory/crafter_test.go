package inventory

import "testing"

func TestCrafterCreativeStateAndNBT(t *testing.T) {
	if ItemCrafter >= CrafterStateBase && ItemCrafter < CrafterStateBase+12 {
		t.Fatal("crafter item ID overlaps its state range")
	}
	for _, other := range [][2]int32{
		{PistonBlockStateBase, PistonBlockStateBase + 24},
		{PistonHeadStateBase, PistonHeadStateBase + 24},
		{ObserverStateBase, ObserverStateBase + 12},
		{DispenserStateBase, DispenserStateBase + 12},
		{RespawnAnchorStateBase, RespawnAnchorStateBase + RespawnAnchorMaxCharge + 1},
	} {
		if CrafterStateBase < other[1] && other[0] < CrafterStateBase+12 {
			t.Fatalf("crafter state range overlaps [%d,%d)", other[0], other[1])
		}
	}
	definition, ok := ExtendedBlockByName("minecraft:crafter")
	if !ok || definition.RuntimeID != ItemCrafter || definition.Category != CreativeRedstone {
		t.Fatalf("crafter definition = %+v, found=%t", definition, ok)
	}
	if !IsPlaceableBlock(ItemCrafter) {
		t.Fatal("crafter is not placeable")
	}
	if matches := SearchCreativeCatalog(CreativeRedstone, "minecraft:crafter"); len(matches) != 1 || matches[0].ID != ItemCrafter {
		t.Fatalf("crafter Redstone search results = %+v", matches)
	}
	for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
		for _, triggered := range []bool{false, true} {
			state := CrafterBlockState(facing, triggered)
			gotFacing, gotTriggered, valid := CrafterStateProperties(state)
			if !valid || gotFacing != facing || gotTriggered != triggered {
				t.Errorf("state %d decoded (%d,%t,%t), want (%d,%t,true)", state, gotFacing, gotTriggered, valid, facing, triggered)
			}
			if BlockItemForState(state) != ItemCrafter {
				t.Errorf("state %d maps to item %d", state, BlockItemForState(state))
			}
			name, properties, valid := BlockStateNBT(state)
			if !valid || name != "minecraft:crafter" {
				t.Fatalf("state %d NBT name=%q valid=%t", state, name, valid)
			}
			if restored, valid := BlockStateFromNBT(name, properties); !valid || restored != state {
				t.Errorf("state %d NBT round trip -> %d valid=%t", state, restored, valid)
			}
		}
	}
	if state := CrafterPlacementState(0, 0); state != CrafterBlockState(PistonFacingNorth, false) {
		t.Fatalf("north-facing placement = %d", state)
	}
	if state := CrafterPlacementState(0, 80); state != CrafterBlockState(PistonFacingUp, false) {
		t.Fatalf("up-facing placement = %d", state)
	}
	if _, ok := BlockStateFromNBT("minecraft:crafter", map[string]string{"facing": "north", "triggered": "false", "waterlogged": "false"}); ok {
		t.Fatal("crafter accepted unsupported property")
	}
}

func TestCrafterRecipe(t *testing.T) {
	manager := NewCraftingManager()
	grid := []int32{
		ItemIronIngot, ItemIronIngot, ItemIronIngot,
		ItemIronIngot, ItemCraftingTable, ItemIronIngot,
		ItemRedstoneDust, ItemDropper, ItemRedstoneDust,
	}
	if got, matched := manager.MatchCrafting(grid, 3); !matched || got != (ItemStack{ItemID: ItemCrafter, Count: 1}) {
		t.Fatalf("crafter recipe = (%+v, %t), want one crafter", got, matched)
	}
	wrong := append([]int32(nil), grid...)
	wrong[7] = ItemDispenser
	if got, matched := manager.MatchCrafting(wrong, 3); matched {
		t.Fatalf("wrong crafter recipe matched: %+v", got)
	}
}
