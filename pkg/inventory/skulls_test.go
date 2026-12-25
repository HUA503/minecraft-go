package inventory

import (
	"strconv"
	"testing"
)

func TestSkullCreativePlacementAndStateRoundTrip(t *testing.T) {
	for _, definition := range SkullDefinitions() {
		item, found := ModernCreativeItemByID(definition.ItemID)
		if !found || item.Name != definition.Name || item.Category != CreativeDecoration || !IsPlaceableBlock(definition.ItemID) || GetMaxStackSize(definition.ItemID) != 64 {
			t.Fatalf("skull item %d definition=%+v found=%v placeable=%v", definition.ItemID, item, found, IsPlaceableBlock(definition.ItemID))
		}
		for rotation := 0; rotation < 16; rotation++ {
			state := SkullBlockState(definition.ItemID, false, rotation)
			if !IsPlaceableBlock(state) || BlockItemForState(state) != definition.ItemID {
				t.Fatalf("floor state %d does not map to skull item", state)
			}
			name, props, ok := BlockStateNBT(state)
			if !ok || props["rotation"] != strconv.Itoa(rotation) {
				t.Fatalf("floor state (%d,%d) => %s %v ok=%v", definition.ItemID, rotation, name, props, ok)
			}
			restored, ok := BlockStateFromNBT(name, props)
			if !ok || restored != state {
				t.Fatalf("floor roundtrip got %d, want %d (ok=%v)", restored, state, ok)
			}
		}
		for facing, want := range []string{"north", "east", "south", "west"} {
			state := SkullBlockState(definition.ItemID, true, facing)
			name, props, ok := BlockStateNBT(state)
			if !ok || props["facing"] != want {
				t.Fatalf("wall facing %d => %s %v ok=%v", facing, name, props, ok)
			}
			restored, ok := BlockStateFromNBT(name, props)
			if !ok || restored != state {
				t.Fatalf("wall roundtrip got %d, want %d (ok=%v)", restored, state, ok)
			}
			if boxes, ok := BlockCollisionBoxes(state); !ok || len(boxes) != 1 {
				t.Fatalf("wall state shape=%v ok=%v", boxes, ok)
			}
		}
	}
}

func TestSkullPlacementOrientation(t *testing.T) {
	if state, ok := SkullPlacementState(ItemSkeletonSkull, 0, 1, 0, 0); !ok {
		t.Fatal("top placement rejected")
	} else if _, wall, facing, valid := SkullStateProperties(state); !valid || wall || facing != 0 {
		t.Fatalf("top placement decoded (%v,%d,%v)", wall, facing, valid)
	}
	if state, ok := SkullPlacementState(ItemPiglinHead, 1, 0, 0, 0); !ok {
		t.Fatal("side placement rejected")
	} else if item, wall, facing, valid := SkullStateProperties(state); !valid || item != ItemPiglinHead || !wall || facing != 1 {
		t.Fatalf("side placement decoded (%d,%v,%d,%v)", item, wall, facing, valid)
	}
	if _, ok := SkullPlacementState(ItemSkeletonSkull, 0, 0, 0, 0); ok {
		t.Fatal("zero face should be invalid")
	}
}
