package inventory

import "testing"

func TestRedstoneWireStateAndNBTRoundTrip(t *testing.T) {
	for power := 0; power <= 15; power++ {
		for shape := 0; shape < redstoneWireShapeCount; shape++ {
			encoded := shape
			var connections [4]int
			for direction := range connections {
				connections[direction] = encoded % 3
				encoded /= 3
			}
			state := RedstoneWireBlockState(power, connections)
			gotPower, gotConnections, ok := RedstoneWireStateProperties(state)
			if !ok || gotPower != power || gotConnections != connections {
				t.Fatalf("wire state did not round trip: power=%d connections=%v got=(%d,%v,%t)", power, connections, gotPower, gotConnections, ok)
			}
			name, props, ok := BlockStateNBT(state)
			if !ok || name != "minecraft:redstone_wire" {
				t.Fatalf("wire state NBT name=(%q,%t)", name, ok)
			}
			decoded, ok := BlockStateFromNBT(name, props)
			if !ok || decoded != state {
				t.Fatalf("wire NBT did not round trip: state=%d decoded=%d valid=%t properties=%v", state, decoded, ok, props)
			}
			if BlockItemForState(state) != ItemRedstoneDust || !IsPlaceableBlock(state) || GetBlockHardness(state) != 0 {
				t.Errorf("wire state %d item/placeability/hardness not canonical", state)
			}
		}
	}
	if !IsReplaceableBlock(RedstoneWireBlockState(0, [4]int{})) {
		t.Fatal("redstone wire should be replaceable by a block")
	}
	if _, ok := RedstoneWireBlockStateNBT(RedstoneWireStateBase - 1); ok {
		t.Fatal("invalid runtime state encoded as redstone wire")
	}
}
