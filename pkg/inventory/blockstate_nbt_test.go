package inventory

import "testing"

func TestBlockStateNBTPropertyRoundTrip(t *testing.T) {
	stair, ok := StairBlockState(FirstWoodStairItem, StairFacing(3), true)
	if !ok {
		t.Fatal("construct stair fixture")
	}
	slab, ok := SlabPlacementState(ItemOakSlab, -1, 1)
	if !ok {
		t.Fatal("construct slab fixture")
	}
	gate := FenceGateBlockState(FirstWoodFenceGateItem+2, 3, true, true)
	door := WoodDoorBlockState(ItemOakDoor, 2, true, true, true)
	trapdoor := IronTrapdoorBlockState(1, true, true)
	button := ButtonBlockState(ItemOakButton, 5, true)
	plate := WeightedPressurePlateBlockState(ItemHeavyWeightedPressurePlate, 9)
	bed := BedBlockState(FirstColoredBedItem+4, 1, true)
	chain, _ := IronChainBlockState(2)
	candle := CandleBlockState(FirstCandleItem+2, 3, true)

	cases := []struct {
		name  string
		state int32
	}{
		{"farmland moisture", FarmlandBlockState(7)},
		{"carrot age", CropBlockState(CropCarrot, 3)},
		{"stair facing and half", stair},
		{"slab half", slab},
		{"fence gate", gate},
		{"door", door},
		{"iron trapdoor", trapdoor},
		{"button", button},
		{"weighted pressure plate", plate},
		{"bed", bed},
		{"chain axis", chain},
		{"candle count and light", candle},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			registryName, properties, ok := BlockStateNBT(tc.state)
			if !ok {
				t.Fatalf("BlockStateNBT(%d) failed", tc.state)
			}
			got, ok := BlockStateFromNBT(registryName, properties)
			if !ok || got != tc.state {
				t.Fatalf("state round trip = (%d,%v), want (%d,true); name=%s properties=%v", got, ok, tc.state, registryName, properties)
			}
		})
	}
}

func TestBlockStateFromNBTRejectsPropertiesTheRuntimeCannotRepresent(t *testing.T) {
	for _, properties := range []map[string]string{
		{"axis": "invalid"},
		{"unknown": "value"},
	} {
		if _, ok := BlockStateFromNBT("minecraft:stone", properties); ok {
			t.Errorf("accepted unsupported stone properties %v", properties)
		}
	}
	props := map[string]string{"facing": "west", "half": "top", "shape": "straight", "waterlogged": "false"}
	state, ok := BlockStateFromNBT("minecraft:oak_stairs", props)
	if !ok {
		t.Fatalf("valid Java stair properties rejected: %v", props)
	}
	want, ok := StairBlockState(FirstWoodStairItem, StairFacing(3), true)
	if !ok || state != want {
		t.Fatalf("Java stair properties decoded to %d, want %d", state, want)
	}
	invalid := map[string]string{"facing": "west", "half": "top", "shape": "straight", "waterlogged": "true"}
	if _, ok := BlockStateFromNBT("minecraft:oak_stairs", invalid); ok {
		t.Errorf("accepted waterlogged stair state unsupported by runtime")
	}
	if _, ok := BlockStateFromNBT("minecraft:red_bed", map[string]string{"facing": "east", "part": "head", "occupied": "true"}); ok {
		t.Errorf("accepted occupied bed state unsupported by runtime")
	}
	if _, ok := BlockStateFromNBT("minecraft:pitcher_crop", map[string]string{"age": "4", "half": "upper"}); ok {
		t.Errorf("accepted upper pitcher-crop half unsupported by runtime")
	}
	if _, ok := BlockStateFromNBT("minecraft:oak_button", map[string]string{"face": "floor", "facing": "east", "powered": "false"}); ok {
		t.Errorf("accepted floor button orientation unsupported by runtime")
	}
	if _, ok := BlockStateFromNBT("minecraft:oak_button", map[string]string{"face": "floor", "facing": "south", "powered": "false"}); !ok {
		t.Errorf("rejected representable floor button orientation")
	}
}
