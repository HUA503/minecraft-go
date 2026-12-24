package inventory

import "testing"

func TestDispenserCreativeStateAndNBT(t *testing.T) {
	stateRanges := [][2]int32{
		{PistonBlockStateBase, PistonBlockStateBase + 24},
		{PistonHeadStateBase, PistonHeadStateBase + 24},
		{ObserverStateBase, ObserverStateBase + 12},
		{RespawnAnchorStateBase, RespawnAnchorStateBase + RespawnAnchorMaxCharge + 1},
	}
	for index, stateRange := range stateRanges {
		if DispenserStateBase < stateRange[1] && stateRange[0] < DispenserStateBase+12 {
			t.Fatalf("dispenser state range overlaps custom state range %d", index)
		}
		if ItemDispenser >= stateRange[0] && ItemDispenser < stateRange[1] {
			t.Fatalf("dispenser item ID overlaps custom state range %d", index)
		}
	}
	if ItemDispenser >= DispenserStateBase && ItemDispenser < DispenserStateBase+12 {
		t.Fatal("dispenser item ID overlaps its block-state range")
	}
	definition, ok := ExtendedBlockByName("minecraft:dispenser")
	if !ok || definition.RuntimeID != ItemDispenser || definition.Category != CreativeRedstone {
		t.Fatalf("dispenser definition = %+v, found=%t", definition, ok)
	}
	if !IsPlaceableBlock(ItemDispenser) {
		t.Fatal("dispenser is not placeable")
	}
	found := false
	for _, item := range CreativeCatalog(CreativeRedstone) {
		if item.ID == ItemDispenser && creativeItemRegistryName(item.ID) == "minecraft:dispenser" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("dispenser is missing from Redstone creative tab")
	}
	for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
		for _, triggered := range []bool{false, true} {
			state := DispenserBlockState(facing, triggered)
			gotFacing, gotTriggered, valid := DispenserStateProperties(state)
			if !valid || gotFacing != facing || gotTriggered != triggered {
				t.Errorf("state=%d decoded (%d,%t,%t), want (%d,%t,true)", state, gotFacing, gotTriggered, valid, facing, triggered)
			}
			if BlockItemForState(state) != ItemDispenser {
				t.Errorf("state %d maps to item %d", state, BlockItemForState(state))
			}
			name, props, valid := BlockStateNBT(state)
			if !valid || name != "minecraft:dispenser" {
				t.Fatalf("state %d NBT name=%q valid=%t", state, name, valid)
			}
			if restored, ok := BlockStateFromNBT(name, props); !ok || restored != state {
				t.Errorf("state %d NBT round trip -> %d valid=%t", state, restored, ok)
			}
		}
	}
	if state := DispenserPlacementState(0, 0); state != DispenserBlockState(PistonFacingNorth, false) {
		t.Fatalf("north player placement produced state %d", state)
	}
	if _, ok := BlockStateFromNBT("minecraft:dispenser", map[string]string{"facing": "north", "triggered": "false", "waterlogged": "false"}); ok {
		t.Fatal("dispenser accepted unsupported waterlogged property")
	}
}

func TestDispenserRecipe(t *testing.T) {
	manager := NewCraftingManager()
	grid := []int32{
		ItemCobblestone, ItemCobblestone, ItemCobblestone,
		ItemCobblestone, ItemBow, ItemCobblestone,
		ItemCobblestone, ItemRedstoneDust, ItemCobblestone,
	}
	if got, matched := manager.MatchCrafting(grid, 3); !matched || got != (ItemStack{ItemID: ItemDispenser, Count: 1}) {
		t.Fatalf("dispenser recipe = (%+v, %t), want one dispenser", got, matched)
	}
	wrong := append([]int32(nil), grid...)
	wrong[7], wrong[4] = wrong[4], wrong[7]
	if got, matched := manager.MatchCrafting(wrong, 3); matched {
		t.Fatalf("incorrect dispenser recipe matched: %+v", got)
	}
}
