package inventory

import "testing"

func TestTargetStateAndBlockStateNBTRoundTrip(t *testing.T) {
	for power := 0; power <= 15; power++ {
		state := TargetBlockState(power)
		gotPower, ok := TargetStatePower(state)
		if !ok || gotPower != power || !IsTargetBlock(state) || BlockItemForState(state) != ItemTarget {
			t.Fatalf("power %d encoded as %d, decode=(%d,%t), target=%t item=%d", power, state, gotPower, ok, IsTargetBlock(state), BlockItemForState(state))
		}
		name, props, ok := BlockStateNBT(state)
		if !ok || name != "minecraft:target" {
			t.Fatalf("BlockStateNBT(%d)=(%q,%v,%t)", state, name, props, ok)
		}
		if decoded, ok := BlockStateFromNBT(name, props); !ok || decoded != state {
			t.Fatalf("NBT round trip for power %d=(%d,%t)", power, decoded, ok)
		}
	}
	if !IsPlaceableBlock(ItemTarget) || CreativeItemDisplayName(ItemTarget) == "" {
		t.Fatal("target is missing from placeable/creative catalog")
	}
}

func TestTargetRejectsInvalidPowerStates(t *testing.T) {
	for _, power := range []int{-1, 16} {
		if got := TargetBlockState(power); got != 0 {
			t.Errorf("TargetBlockState(%d)=%d, want invalid sentinel 0", power, got)
		}
	}
	for _, props := range []map[string]string{{}, {"power": "16"}, {"power": "-1"}, {"power": "1", "facing": "north"}} {
		if state, ok := BlockStateFromNBT("minecraft:target", props); ok {
			t.Errorf("accepted invalid target properties %v as state %d", props, state)
		}
	}
}
