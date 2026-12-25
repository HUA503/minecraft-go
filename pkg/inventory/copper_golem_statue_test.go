package inventory

import "testing"

func TestCopperGolemStatueVariantsAndBlockStateRoundTrip(t *testing.T) {
	defs := CopperGolemStatueDefinitions()
	if len(defs) != 8 {
		t.Fatalf("statue item variants=%d, want 8", len(defs))
	}
	for _, def := range defs {
		creative, ok := ModernCreativeItemByID(def.ItemID)
		if !ok || creative.Name != def.Name || creative.Category != CreativeFunctional || !IsPlaceableBlock(def.ItemID) {
			t.Fatalf("statue item %d missing creative/placeable definition: %+v ok=%t", def.ItemID, creative, ok)
		}
		for pose := CopperGolemPoseStanding; pose <= CopperGolemPoseStar; pose++ {
			for facing := 0; facing < 4; facing++ {
				for _, waterlogged := range []bool{false, true} {
					state := CopperGolemStatueBlockState(def.ItemID, pose, facing, waterlogged)
					gotItem, gotPose, gotFacing, gotWater, valid := CopperGolemStatueStateProperties(state)
					if !valid || gotItem != def.ItemID || gotPose != pose || gotFacing != facing || gotWater != waterlogged {
						t.Fatalf("state %d properties=(%d,%d,%d,%t,%t)", state, gotItem, gotPose, gotFacing, gotWater, valid)
					}
					if BlockItemForState(state) != def.ItemID || !IsPlaceableBlock(state) {
						t.Fatalf("state %d is not placeable as %d", state, def.ItemID)
					}
					name, props, encoded := BlockStateNBT(state)
					if !encoded || name != def.Name || props["facing"] != [...]string{"north", "east", "south", "west"}[facing] {
						t.Fatalf("state NBT %d => %q %v", state, name, props)
					}
					restored, decoded := BlockStateFromNBT(name, props)
					if !decoded || restored != state {
						t.Fatalf("NBT roundtrip %d => %d (ok=%t)", state, restored, decoded)
					}
				}
			}
		}
	}
}

func TestCopperGolemStatuePlacementAndPoseCycle(t *testing.T) {
	state, ok := CopperGolemStatuePlacementState(FirstCopperGolemStatueItem, 1, 0)
	if !ok {
		t.Fatal("statue placement rejected")
	}
	item, pose, facing, wet, decoded := CopperGolemStatueStateProperties(state)
	if !decoded || item != FirstCopperGolemStatueItem || pose != CopperGolemPoseStanding || facing != 0 || wet {
		t.Fatalf("placement properties=(%d,%d,%d,%t,%t)", item, pose, facing, wet, decoded)
	}
	for want := CopperGolemPoseSitting; want <= CopperGolemPoseStar; want++ {
		state, ok = CopperGolemStatueCyclePose(state)
		_, pose, _, _, decoded = CopperGolemStatueStateProperties(state)
		if !ok || !decoded || pose != want {
			t.Fatalf("cycle pose=%d valid=%t, want %d", pose, decoded, want)
		}
	}
	state, ok = CopperGolemStatueCyclePose(state)
	_, pose, _, _, decoded = CopperGolemStatueStateProperties(state)
	if !ok || !decoded || pose != CopperGolemPoseStanding {
		t.Fatalf("pose cycle did not wrap: pose=%d valid=%t", pose, decoded)
	}
}

func TestCopperGolemStatueModelShapesAreNonEmpty(t *testing.T) {
	for pose := CopperGolemPoseStanding; pose <= CopperGolemPoseStar; pose++ {
		boxes, ok := CopperGolemStatueModelBoxes(CopperGolemStatueBlockState(FirstCopperGolemStatueItem, pose, 0, false))
		if !ok || len(boxes) < 5 {
			t.Fatalf("pose %d has %d boxes, ok=%t", pose, len(boxes), ok)
		}
	}
}

func TestCopperGolemStatueWaxAndAxePreserveBlockProperties(t *testing.T) {
	for _, definition := range CopperGolemStatueDefinitions() {
		for pose := CopperGolemPoseStanding; pose <= CopperGolemPoseStar; pose++ {
			state := CopperGolemStatueBlockState(definition.ItemID, pose, 3, true)
			if definition.Waxed {
				unwaxed, changed := CopperGolemStatueAxe(state)
				if !changed {
					t.Fatalf("axe did not remove wax from %s", definition.Name)
				}
				item, gotPose, facing, wet, _ := CopperGolemStatueStateProperties(unwaxed)
				if item != definition.ItemID-4 || gotPose != pose || facing != 3 || !wet {
					t.Fatalf("unwax result properties = (%d,%d,%d,%t)", item, gotPose, facing, wet)
				}
				continue
			}
			waxed, changed := CopperGolemStatueWax(state)
			if !changed {
				t.Fatalf("honeycomb did not wax %s", definition.Name)
			}
			item, gotPose, facing, wet, _ := CopperGolemStatueStateProperties(waxed)
			if item != definition.ItemID+4 || gotPose != pose || facing != 3 || !wet {
				t.Fatalf("wax result properties = (%d,%d,%d,%t)", item, gotPose, facing, wet)
			}
			if definition.Oxidation == 0 {
				if after, stripped := CopperGolemStatueAxe(state); stripped || after != state {
					t.Fatalf("axe changed unoxidized statue: state=%d after=%d changed=%t", state, after, stripped)
				}
			} else {
				after, stripped := CopperGolemStatueAxe(state)
				if !stripped {
					t.Fatalf("axe did not strip oxidation from %s", definition.Name)
				}
				item, gotPose, facing, wet, _ := CopperGolemStatueStateProperties(after)
				if item != definition.ItemID-1 || gotPose != pose || facing != 3 || !wet {
					t.Fatalf("strip result properties = (%d,%d,%d,%t)", item, gotPose, facing, wet)
				}
			}
		}
		if definition.Waxed {
			state := CopperGolemStatueBlockState(definition.ItemID, CopperGolemPoseStanding, 0, false)
			if after, changed := CopperGolemStatueWax(state); changed || after != state {
				t.Fatalf("honeycomb changed already waxed statue %s", definition.Name)
			}
		}
	}
}
