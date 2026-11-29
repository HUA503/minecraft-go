package inventory

import "testing"

func TestStrawBedCreativeEntryAndRecipe(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemStrawBed)
	if !ok || definition.Name != "minecraft:straw_bed" || definition.Category != CreativeFunctional {
		t.Fatalf("straw bed block definition = %+v, %t", definition, ok)
	}
	if !IsPlaceableBlock(ItemStrawBed) || GetMaxStackSize(ItemStrawBed) != 1 {
		t.Fatal("straw bed should be a placeable, non-stackable item")
	}
	if items := SearchCreativeCatalog(CreativeFunctional, "minecraft:straw_bed"); len(items) != 1 || items[0].ID != ItemStrawBed {
		t.Fatalf("functional tab straw bed entry = %+v", items)
	}
	grid := []int32{ItemHayBale, ItemHayBale, ItemHayBale, ItemAir, ItemAir, ItemAir, ItemAir, ItemAir, ItemAir}
	crafted, ok := NewCraftingManager().MatchCrafting(grid, 3)
	if !ok || crafted.ItemID != ItemStrawBed || crafted.Count != 4 {
		t.Fatalf("straw bed recipe = %+v, %t", crafted, ok)
	}
}

func TestStrawBedStatesPairHorizontallyForEveryFacing(t *testing.T) {
	for facing := 0; facing < 4; facing++ {
		foot := StrawBedBlockState(ItemStrawBed, facing, false)
		dx, dz, head, ok := StrawBedOtherHalf(foot)
		if !ok {
			t.Fatalf("foot state %d has no head half", foot)
		}
		item, gotFacing, isHead, ok := StrawBedStateProperties(head)
		if !ok || item != ItemStrawBed || gotFacing != facing || !isHead {
			t.Fatalf("head state %d properties = %d/%d/%t/%t", head, item, gotFacing, isHead, ok)
		}
		backX, backZ, pairedFoot, ok := StrawBedOtherHalf(head)
		if !ok || backX != -dx || backZ != -dz || pairedFoot != foot {
			t.Fatalf("head state %d reverse pair = (%d,%d,%d,%t), want (%d,%d,%d,true)", head, backX, backZ, pairedFoot, ok, -dx, -dz, foot)
		}
	}
	for _, tc := range []struct {
		yaw    float64
		facing int
	}{{0, 0}, {90, 1}, {180, 2}, {-90, 3}} {
		state, ok := StrawBedPlacementState(ItemStrawBed, tc.yaw)
		_, facing, head, valid := StrawBedStateProperties(state)
		if !ok || !valid || head || facing != tc.facing {
			t.Errorf("straw bed placement yaw %.0f => state %d, facing %d head %t ok %t; want facing %d foot", tc.yaw, state, facing, head, valid, tc.facing)
		}
	}
}

func TestColoredBedsAreCatalogedPlaceableAndCraftable(t *testing.T) {
	crafting := NewCraftingManager()
	if got := LastColoredBedItem - FirstColoredBedItem + 1; got != 16 {
		t.Fatalf("colored bed variants = %d, want 16", got)
	}
	for index, color := range bedColors {
		id := FirstColoredBedItem + int32(index)
		definition, ok := ExtendedBlockByID(id)
		wantName := "minecraft:" + color.name + "_bed"
		if !ok || definition.Name != wantName || definition.Category != CreativeFunctional {
			t.Errorf("bed %s definition = %+v, %t", wantName, definition, ok)
			continue
		}
		if !IsPlaceableBlock(id) || GetMaxStackSize(id) != 1 {
			t.Errorf("bed %s must be placeable and non-stackable", wantName)
		}
		if found := SearchCreativeCatalog(CreativeFunctional, wantName); len(found) != 1 || found[0].ID != id {
			t.Errorf("functional catalog entry for %s = %+v", wantName, found)
		}
		for facing := 0; facing < 4; facing++ {
			foot := BedBlockState(id, facing, false)
			mattress, legs, modelOK := BedModelBoxes(foot)
			if !modelOK || len(legs) != 2 || mattress.MinY != 3.0/16 || mattress.MaxY != 9.0/16 {
				t.Errorf("bed %s model geometry = %+v / %+v / %t", wantName, mattress, legs, modelOK)
			}
			for _, leg := range legs {
				if leg.MinY != 0 || leg.MaxY != 3.0/16 {
					t.Errorf("bed %s facing %d leg vertical extent = [%v,%v]", wantName, facing, leg.MinY, leg.MaxY)
				}
			}
			dx, dz, head, valid := BedOtherHalf(foot)
			gotItem, gotFacing, gotHead, stateValid := BedStateProperties(head)
			if !valid || !stateValid || gotItem != id || gotFacing != facing || !gotHead {
				t.Errorf("bed %s facing %d paired state = %d (%d,%d,%t,%t)", wantName, facing, head, gotItem, gotFacing, gotHead, stateValid)
			}
			backX, backZ, back, backValid := BedOtherHalf(head)
			if !backValid || back != foot || backX != -dx || backZ != -dz {
				t.Errorf("bed %s facing %d reverse pair = %d (%d,%d,%t)", wantName, facing, back, backX, backZ, backValid)
			}
		}
		woolID := int32(35)
		if color.name != "white" {
			wool, exists := ExtendedBlockByName("minecraft:" + color.name + "_wool")
			if !exists {
				t.Fatalf("missing %s wool source for bed recipe", color.name)
			}
			woolID = wool.RuntimeID
		}
		grid := []int32{woolID, woolID, woolID, ItemOakPlanks, ItemOakPlanks, ItemOakPlanks, ItemAir, ItemAir, ItemAir}
		crafted, matched := crafting.MatchCrafting(grid, 3)
		if !matched || crafted.ItemID != id || crafted.Count != 1 {
			t.Errorf("bed recipe for %s = %+v, %t", color.name, crafted, matched)
		}
	}
	red, _ := ExtendedBlockByName("minecraft:red_bed")
	dyed, ok := crafting.MatchCrafting([]int32{FirstColoredBedItem, ItemRedDye, ItemAir, ItemAir}, 2)
	if !ok || dyed.ItemID != red.RuntimeID || dyed.Count != 1 {
		t.Fatalf("white-bed dye recipe = %+v, %t", dyed, ok)
	}
}
