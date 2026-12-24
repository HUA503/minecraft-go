package inventory

import (
	"math"
	"testing"
)

func TestPistonBlockStateRoundTrip(t *testing.T) {
	for _, itemID := range []int32{ItemPiston, ItemStickyPiston} {
		for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
			state := PistonBlockState(itemID, facing)
			gotItemID, gotFacing, ok := PistonStateProperties(state)
			if !ok || gotItemID != itemID || gotFacing != facing {
				t.Errorf("state round trip item=%d facing=%d -> (%d,%d,%t)", itemID, facing, gotItemID, gotFacing, ok)
			}
		}
	}
	if PistonBlockState(ItemPiston, PistonFacing(-1)) != 0 || PistonBlockState(ItemStickyPiston, PistonFacingEast+1) != 0 || PistonBlockState(1, PistonFacingNorth) != 0 {
		t.Fatal("invalid piston state inputs must return zero")
	}
	for _, state := range []int32{PistonBlockStateBase - 1, PistonBlockStateBase + 24} {
		if _, _, ok := PistonStateProperties(state); ok {
			t.Errorf("out-of-range state %d decoded as a piston", state)
		}
	}
}

func TestPistonExtendedAndHeadStateProperties(t *testing.T) {
	for _, itemID := range []int32{ItemPiston, ItemStickyPiston} {
		for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
			for _, extended := range []bool{false, true} {
				state := PistonBlockStateExtended(itemID, facing, extended)
				gotItem, gotFacing, gotExtended, ok := PistonStatePropertiesExtended(state)
				if !ok || gotItem != itemID || gotFacing != facing || gotExtended != extended {
					t.Errorf("extended state round trip = (%d,%d,%t,%t)", gotItem, gotFacing, gotExtended, ok)
				}
			}
		}
	}
	for _, facing := range []PistonFacing{PistonFacingDown, PistonFacingUp, PistonFacingNorth, PistonFacingSouth, PistonFacingWest, PistonFacingEast} {
		for _, sticky := range []bool{false, true} {
			for _, short := range []bool{false, true} {
				state := PistonHeadBlockState(facing, sticky, short)
				gotFacing, gotSticky, gotShort, ok := PistonHeadStateProperties(state)
				if !ok || gotFacing != facing || gotSticky != sticky || gotShort != short {
					t.Errorf("head state round trip = (%d,%t,%t,%t)", gotFacing, gotSticky, gotShort, ok)
				}
				if boxes, ok := PistonHeadModelBoxes(state); !ok || len(boxes) != 2 {
					t.Errorf("head model boxes=%v, valid=%t", boxes, ok)
				}
			}
		}
	}
}

func TestPistonPlacementStateFromYawAndPitch(t *testing.T) {
	tests := []struct {
		name  string
		item  int32
		yaw   float64
		pitch float64
		want  PistonFacing
	}{
		{"north", ItemPiston, 0, 0, PistonFacingNorth},
		{"east", ItemPiston, 90, 0, PistonFacingEast},
		{"south", ItemPiston, 180, 0, PistonFacingSouth},
		{"west", ItemPiston, 270, 0, PistonFacingWest},
		{"wrapped negative yaw", ItemStickyPiston, -90, 0, PistonFacingWest},
		{"up from downward view", ItemPiston, 0, 45, PistonFacingUp},
		{"down from upward view", ItemStickyPiston, 0, -45, PistonFacingDown},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := PistonPlacementState(test.item, test.yaw, test.pitch)
			gotItem, gotFacing, ok := PistonStateProperties(state)
			if !ok || gotItem != test.item || gotFacing != test.want {
				t.Fatalf("placement state = (%d,%d,%t), want item=%d facing=%d", gotItem, gotFacing, ok, test.item, test.want)
			}
		})
	}
	for _, yaw := range []float64{math.NaN(), math.Inf(1)} {
		if got := PistonPlacementState(ItemPiston, yaw, 0); got != 0 {
			t.Errorf("non-finite yaw %v produced state %d", yaw, got)
		}
	}
	if got := PistonPlacementState(ItemPiston, 0, math.NaN()); got != 0 {
		t.Errorf("non-finite pitch produced state %d", got)
	}
	if got := PistonPlacementState(1, 0, 0); got != 0 {
		t.Errorf("unknown piston item produced state %d", got)
	}
}

func TestPistonBlockDefinitions(t *testing.T) {
	definitions := PistonBlockDefinitions()
	if len(definitions) != 2 {
		t.Fatalf("got %d piston definitions, want 2", len(definitions))
	}
	want := []struct {
		id, drop int32
		name     string
		top      string
	}{
		{ItemPiston, ItemPiston, "minecraft:piston", "piston_top"},
		{ItemStickyPiston, ItemStickyPiston, "minecraft:sticky_piston", "piston_top_sticky"},
	}
	for i, expected := range want {
		got := definitions[i]
		if got.RuntimeID != expected.id || got.DropRuntimeID != expected.drop || got.Name != expected.name || got.TextureTop != expected.top || got.TextureBottom != "piston_bottom" || got.TextureSide != "piston_side" || got.Category != CreativeRedstone {
			t.Errorf("definition[%d] = %+v, want id=%d name=%s top=%s", i, got, expected.id, expected.name, expected.top)
		}
	}
}

func TestPistonAndHeadJavaStateRoundTrip(t *testing.T) {
	for _, itemID := range []int32{ItemPiston, ItemStickyPiston} {
		for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
			for _, extended := range []bool{false, true} {
				state := PistonBlockStateExtended(itemID, facing, extended)
				name, properties, ok := BlockStateNBT(state)
				if !ok {
					t.Fatalf("state %d has no Java palette form", state)
				}
				got, ok := BlockStateFromNBT(name, properties)
				if !ok || got != state {
					t.Errorf("Java piston state %q %v round-trips to %d,%t; want %d", name, properties, got, ok, state)
				}
			}
		}
	}
	for _, facing := range []PistonFacing{PistonFacingDown, PistonFacingUp, PistonFacingNorth, PistonFacingSouth, PistonFacingWest, PistonFacingEast} {
		for _, sticky := range []bool{false, true} {
			for _, short := range []bool{false, true} {
				state := PistonHeadBlockState(facing, sticky, short)
				name, properties, ok := BlockStateNBT(state)
				got, parsed := BlockStateFromNBT(name, properties)
				if !ok || !parsed || name != "minecraft:piston_head" || got != state {
					t.Errorf("head state %d round-trips to %q %v -> %d (%t,%t)", state, name, properties, got, ok, parsed)
				}
			}
		}
	}
}

func TestPistonsRegisterAsPlaceableCreativeRedstoneBlocks(t *testing.T) {
	wantNames := map[int32]string{ItemPiston: "minecraft:piston", ItemStickyPiston: "minecraft:sticky_piston"}
	for itemID, name := range wantNames {
		definition, ok := ExtendedBlockByID(itemID)
		if !ok || definition.Name != name || definition.Category != CreativeRedstone || !IsPlaceableBlock(itemID) {
			t.Fatalf("piston definition for %s = %+v, ok=%t, placeable=%t", name, definition, ok, IsPlaceableBlock(itemID))
		}
		found := false
		for _, item := range CreativeCatalog(CreativeRedstone) {
			if item.ID == itemID && creativeItemRegistryName(item.ID) == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%s is missing from the Redstone creative tab", name)
		}
	}
}

func TestPistonBlockStateMapsToItemAndVanillaNBT(t *testing.T) {
	for _, itemID := range []int32{ItemPiston, ItemStickyPiston} {
		for facing := PistonFacingDown; facing <= PistonFacingEast; facing++ {
			state := PistonBlockState(itemID, facing)
			if BlockItemForState(state) != itemID || BlockTextureForState(state) != state || !IsPlaceableBlock(state) {
				t.Errorf("state %d did not resolve to item %d, self texture and placeable", state, itemID)
			}
			name, properties, ok := BlockStateNBT(state)
			if !ok || name != creativeItemRegistryName(itemID) || properties["facing"] != pistonFacingName(facing) || properties["extended"] != "false" {
				t.Errorf("state %d NBT = (%s,%v,%t)", state, name, properties, ok)
			}
			if restored, ok := BlockStateFromNBT(name, properties); !ok || restored != state {
				t.Errorf("state %d NBT restored to %d, ok=%t", state, restored, ok)
			}
		}
	}
	if state, ok := BlockStateFromNBT("minecraft:piston", map[string]string{"extended": "true", "facing": "north"}); !ok {
		t.Fatal("extended piston state was rejected")
	} else if item, facing, extended, valid := PistonStatePropertiesExtended(state); !valid || item != ItemPiston || facing != PistonFacingNorth || !extended {
		t.Fatalf("extended piston decoded as (%d,%d,%t,%t)", item, facing, extended, valid)
	}
}
