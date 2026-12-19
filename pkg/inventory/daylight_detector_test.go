package inventory

import "testing"

func TestDaylightDetectorDefinitionAndStates(t *testing.T) {
	definition, ok := ExtendedBlockByName("minecraft:daylight_detector")
	if !ok || definition.RuntimeID != ItemDaylightDetector || definition.Category != CreativeRedstone || !IsPlaceableBlock(ItemDaylightDetector) {
		t.Fatalf("daylight detector definition=%+v found=%t placeable=%t", definition, ok, IsPlaceableBlock(ItemDaylightDetector))
	}
	if item := BlockItemForState(DaylightDetectorBlockState(12, true)); item != ItemDaylightDetector {
		t.Fatalf("daylight detector state maps to item %d", item)
	}
	for inverted := false; ; inverted = true {
		for power := 0; power <= 15; power++ {
			state := DaylightDetectorBlockState(power, inverted)
			gotPower, gotInverted, valid := DaylightDetectorStateProperties(state)
			name, props, encoded := BlockStateNBT(state)
			restored, decoded := BlockStateFromNBT(name, props)
			if !valid || gotPower != power || gotInverted != inverted || !encoded || !decoded || restored != state {
				t.Fatalf("state round trip power=%d inverted=%t => %d, %v, %v / %s %v / %d %v", power, inverted, gotPower, gotInverted, valid, name, props, restored, decoded)
			}
		}
		if inverted {
			break
		}
	}
	if _, ok := BlockStateFromNBT("minecraft:daylight_detector", map[string]string{"power": "16", "inverted": "false"}); ok {
		t.Fatal("accepted out-of-range detector power")
	}
	boxes, ok := BlockCollisionBoxes(DaylightDetectorBlockState(0, false))
	if !ok || len(boxes) != 1 || boxes[0].MaxY != 6.0/16 {
		t.Fatalf("daylight detector collision boxes=%+v valid=%t", boxes, ok)
	}
}

func TestDaylightDetectorCraftingAcceptsWoodSlabs(t *testing.T) {
	grid := []int32{
		ItemGlass, ItemGlass, ItemGlass,
		ItemNetherQuartz, ItemNetherQuartz, ItemNetherQuartz,
		FirstWoodSlabItem + 6, FirstWoodSlabItem + 9, FirstWoodSlabItem + 12,
	}
	output, ok := NewCraftingManager().MatchCrafting(grid, 3)
	if !ok || output.ItemID != ItemDaylightDetector || output.Count != 1 {
		t.Fatalf("daylight detector recipe output=%+v matched=%t", output, ok)
	}
}
