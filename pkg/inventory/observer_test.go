package inventory

import "testing"

func TestObserverStatesNBTPlacementAndCreativeCatalog(t *testing.T) {
	if ObserverStateBase == ItemObserver {
		t.Fatal("observer item ID collides with its block-state range")
	}
	stateRanges := [][2]int32{
		{PistonBlockStateBase, PistonBlockStateBase + 24},
		{PistonHeadStateBase, PistonHeadStateBase + 24},
		{RespawnAnchorStateBase, RespawnAnchorStateBase + RespawnAnchorMaxCharge + 1},
	}
	for index, stateRange := range stateRanges {
		if ObserverStateBase < stateRange[1] && stateRange[0] < ObserverStateBase+12 {
			t.Fatalf("observer state range overlaps custom state range %d", index)
		}
		if ItemObserver >= stateRange[0] && ItemObserver < stateRange[1] {
			t.Fatalf("observer item ID overlaps custom state range %d", index)
		}
	}
	definition, ok := ExtendedBlockByName("minecraft:observer")
	if !ok || definition.RuntimeID != ItemObserver || definition.Category != CreativeRedstone {
		t.Fatalf("observer creative definition = %+v, found=%t", definition, ok)
	}
	if !IsPlaceableBlock(ItemObserver) {
		t.Fatal("observer is not placeable")
	}
	found := false
	for _, item := range CreativeCatalog(CreativeRedstone) {
		if item.ID == ItemObserver && creativeItemRegistryName(item.ID) == "minecraft:observer" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("observer is missing from the Redstone creative catalog")
	}
	for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
		for _, powered := range []bool{false, true} {
			state := ObserverBlockState(facing, powered)
			gotFacing, gotPowered, ok := ObserverStateProperties(state)
			if !ok || gotFacing != facing || gotPowered != powered {
				t.Fatalf("observer state %d decoded (%d,%t,%t), want (%d,%t,true)", state, gotFacing, gotPowered, ok, facing, powered)
			}
			name, props, ok := BlockStateNBT(state)
			if !ok || name != "minecraft:observer" {
				t.Fatalf("observer NBT = %q %+v, found=%t", name, props, ok)
			}
			if restored, valid := BlockStateFromNBT(name, props); !valid || restored != state {
				t.Errorf("observer NBT round trip state=%d => %d, valid=%t", state, restored, valid)
			}
		}
	}
	if _, ok := BlockStateFromNBT("minecraft:observer", map[string]string{"facing": "north", "powered": "false", "waterlogged": "false"}); ok {
		t.Fatal("observer accepted an unsupported property")
	}
	if state := ObserverPlacementState(0, 0); state != ObserverBlockState(PistonFacingNorth, false) {
		t.Fatalf("north-facing player placement points observer at %d, want north", state)
	}
	if ObserverPlacementState(0, -90) != ObserverBlockState(PistonFacingDown, false) {
		t.Fatal("downward placement did not point observer into the clicked surface")
	}
}
