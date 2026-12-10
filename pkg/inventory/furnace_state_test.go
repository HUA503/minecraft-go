package inventory

import "testing"

func TestFurnaceFacingAndLitStatesRoundTripThroughJavaNBT(t *testing.T) {
	for _, itemID := range []int32{ItemFurnace, ItemSmoker, ItemBlastFurnace} {
		for facing := 0; facing < 4; facing++ {
			for _, lit := range []bool{false, true} {
				state := FurnaceBlockState(itemID, facing, lit)
				gotItem, gotFacing, gotLit, ok := FurnaceStateProperties(state)
				if !ok || gotItem != itemID || gotFacing != facing || gotLit != lit {
					t.Fatalf("state %d properties = %d,%d,%t,%t; want %d,%d,%t,true", state, gotItem, gotFacing, gotLit, ok, itemID, facing, lit)
				}
				if !IsFurnaceBlock(state) || BlockItemForState(state) != itemID {
					t.Fatalf("state %d is not recognized as item %d furnace", state, itemID)
				}
				name, properties, ok := BlockStateNBT(state)
				if !ok {
					t.Fatalf("BlockStateNBT(%d) failed", state)
				}
				if got, ok := BlockStateFromNBT(name, properties); !ok || got != state {
					t.Fatalf("NBT round trip %s%v = %d,%t; want %d", name, properties, got, ok, state)
				}
				wantKind := FurnaceNormal
				if itemID == ItemSmoker {
					wantKind = FurnaceSmoker
				} else if itemID == ItemBlastFurnace {
					wantKind = FurnaceBlast
				}
				if got := FurnaceKindForBlock(state); got != wantKind {
					t.Fatalf("FurnaceKindForBlock(%d) = %d, want %d", state, got, wantKind)
				}
			}
		}
	}
}

func TestLegacyFurnaceIDsKeepLitStateInNBT(t *testing.T) {
	for _, test := range []struct {
		state int32
		lit   bool
	}{{ItemFurnace, false}, {ItemFurnace + 1, true}} {
		name, properties, ok := BlockStateNBT(test.state)
		if !ok || name != "minecraft:furnace" || properties["lit"] != map[bool]string{true: "true", false: "false"}[test.lit] {
			t.Fatalf("legacy furnace state %d encoded as %s%v, valid=%t", test.state, name, properties, ok)
		}
		decoded, ok := BlockStateFromNBT(name, properties)
		if !ok {
			t.Fatalf("could not decode legacy furnace state %d from its Java state", test.state)
		}
		_, _, lit, _ := FurnaceStateProperties(decoded)
		if lit != test.lit {
			t.Fatalf("legacy furnace state %d decoded lit=%t, want %t", test.state, lit, test.lit)
		}
	}
}

func TestFurnacePlacementFacesPlayerAndLitTogglePreservesFacing(t *testing.T) {
	for _, test := range []struct {
		yaw    float64
		facing int
	}{{0, 0}, {90, 3}, {180, 2}, {270, 1}} {
		state, ok := FurnacePlacementState(ItemSmoker, test.yaw)
		itemID, facing, lit, stateOK := FurnaceStateProperties(state)
		if !ok || !stateOK || itemID != ItemSmoker || facing != test.facing || lit {
			t.Fatalf("yaw %.0f placement state = %d (%d,%d,%t,%t), want smoker facing %d unlit", test.yaw, state, itemID, facing, lit, stateOK, test.facing)
		}
		litState, ok := FurnaceStateWithLit(state, true)
		gotItem, gotFacing, gotLit, stateOK := FurnaceStateProperties(litState)
		if !ok || !stateOK || gotItem != itemID || gotFacing != facing || !gotLit {
			t.Fatalf("lit transition for state %d = %d (%d,%d,%t,%t)", state, litState, gotItem, gotFacing, gotLit, stateOK)
		}
	}
	if FurnaceBlockState(ItemFurnace, 4, false) != 0 || FurnaceBlockState(ItemChest, 0, false) != 0 {
		t.Fatal("invalid furnace state properties were accepted")
	}
}
