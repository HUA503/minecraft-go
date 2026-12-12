package inventory

import (
	"strings"
	"testing"
)

func TestStandingAndWallSignStatesRoundTrip(t *testing.T) {
	for wood := 0; wood < 13; wood++ {
		itemID := FirstSignItem + int32(wood*2)
		definition, ok := ExtendedBlockByID(itemID)
		if !ok || !IsPlaceableBlock(itemID) || definition.DropRuntimeID != itemID {
			t.Fatalf("standing sign %d definition=%+v present=%t placeable=%v", itemID, definition, ok, IsPlaceableBlock(itemID))
		}
		for rotation := 0; rotation < 16; rotation++ {
			for _, waterlogged := range []bool{false, true} {
				state := SignBlockState(itemID, rotation, 0, false, waterlogged)
				gotItem, gotRotation, _, wall, gotWet, valid := SignStateProperties(state)
				name, props, nbtOK := BlockStateNBT(state)
				restored, restoreOK := BlockStateFromNBT(name, props)
				if !valid || gotItem != itemID || gotRotation != rotation || wall || gotWet != waterlogged || !nbtOK || !restoreOK || restored != state {
					t.Fatalf("standing sign state %d failed round trip: item=%d rotation=%d wall=%v wet=%v nbt=%q/%v restored=%d (%v)", state, gotItem, gotRotation, wall, gotWet, name, props, restored, restoreOK)
				}
				if BlockItemForState(state) != itemID {
					t.Fatalf("standing sign state %d maps to item %d, want %d", state, BlockItemForState(state), itemID)
				}
			}
		}
		for facing := SignFacingNorth; facing <= SignFacingEast; facing++ {
			for _, waterlogged := range []bool{false, true} {
				state := SignBlockState(itemID, 0, facing, true, waterlogged)
				gotItem, _, gotFacing, wall, gotWet, valid := SignStateProperties(state)
				name, props, nbtOK := BlockStateNBT(state)
				restored, restoreOK := BlockStateFromNBT(name, props)
				if !valid || gotItem != itemID || gotFacing != facing || !wall || gotWet != waterlogged || !nbtOK || !restoreOK || restored != state {
					t.Fatalf("wall sign state %d failed round trip: item=%d facing=%d wall=%v wet=%v nbt=%q/%v restored=%d (%v)", state, gotItem, gotFacing, wall, gotWet, name, props, restored, restoreOK)
				}
			}
		}
	}
}

func TestStandingAndWallSignPlacementState(t *testing.T) {
	itemID := FirstSignItem
	if state := SignPlacementState(itemID, 0, 0, 1, 0, false); state != SignBlockState(itemID, 0, 0, false, false) {
		t.Fatalf("south-facing standing sign state=%d", state)
	}
	if state := SignPlacementState(itemID, 90, 0, -1, 0, false); state != SignBlockState(itemID, 4, 0, false, false) {
		t.Fatalf("west-facing standing sign state=%d", state)
	}
	for _, test := range []struct {
		face   [3]int32
		facing SignFacing
	}{
		{[3]int32{0, 0, -1}, SignFacingNorth},
		{[3]int32{0, 0, 1}, SignFacingSouth},
		{[3]int32{-1, 0, 0}, SignFacingWest},
		{[3]int32{1, 0, 0}, SignFacingEast},
	} {
		state := SignPlacementState(itemID, 0, test.face[0], test.face[1], test.face[2], false)
		gotItem, _, gotFacing, wall, _, ok := SignStateProperties(state)
		if !ok || gotItem != itemID || gotFacing != test.facing || !wall {
			t.Errorf("wall face %v state=(%d,%d,%v,%v)", test.face, gotItem, gotFacing, wall, ok)
		}
	}
	hanging := FirstSignItem + 1
	if state := SignPlacementState(hanging, 45, 0, -1, 0, false); state != HangingSignBlockState(hanging, 2, true, false) {
		t.Fatalf("ceiling-placed hanging sign state=%d", state)
	}
	if state := SignPlacementState(hanging, 0, 1, 0, 0, false); state != WallHangingSignBlockState(hanging, SignFacingEast, false) {
		t.Fatalf("side-placed hanging sign state=%d", state)
	}
	if state := HangingSignPlacementState(hanging, 0, false, false); state != HangingSignBlockState(hanging, 0, false, false) {
		t.Fatalf("V-chain hanging sign state=%d", state)
	}
}

func TestHangingSignStatesAndNBTRoundTrip(t *testing.T) {
	for wood := 0; wood < 13; wood++ {
		itemID := FirstSignItem + int32(wood*2+1)
		definition, ok := ExtendedBlockByID(itemID)
		if !ok || !IsPlaceableBlock(itemID) || definition.DropRuntimeID != itemID {
			t.Fatalf("hanging sign %d definition=%+v present=%t placeable=%v", itemID, definition, ok, IsPlaceableBlock(itemID))
		}
		for rotation := 0; rotation < 16; rotation++ {
			for _, attached := range []bool{false, true} {
				for _, wet := range []bool{false, true} {
					state := HangingSignBlockState(itemID, rotation, attached, wet)
					gotItem, gotRotation, gotAttached, gotWet, valid := HangingSignStateProperties(state)
					name, props, nbtOK := BlockStateNBT(state)
					restored, restoreOK := BlockStateFromNBT(name, props)
					if !valid || gotItem != itemID || gotRotation != rotation || gotAttached != attached || gotWet != wet || !nbtOK || !restoreOK || restored != state || BlockItemForState(state) != itemID {
						t.Fatalf("hanging sign state %d roundtrip item=%d rot=%d attached=%v wet=%v NBT=%s/%v restored=%d", state, gotItem, gotRotation, gotAttached, gotWet, name, props, restored)
					}
				}
			}
		}
	}
}

func TestWallHangingSignStatesAndNBTRoundTrip(t *testing.T) {
	for wood := 0; wood < 13; wood++ {
		itemID := FirstSignItem + int32(wood*2+1)
		for facing := SignFacingNorth; facing <= SignFacingEast; facing++ {
			for _, wet := range []bool{false, true} {
				state := WallHangingSignBlockState(itemID, facing, wet)
				gotItem, gotFacing, gotWet, valid := WallHangingSignStateProperties(state)
				name, props, nbtOK := BlockStateNBT(state)
				restored, restoreOK := BlockStateFromNBT(name, props)
				wantName := strings.Replace(creativeItemRegistryName(itemID), "_hanging_sign", "_wall_hanging_sign", 1)
				if !valid || gotItem != itemID || gotFacing != facing || gotWet != wet || !nbtOK || name != wantName || !restoreOK || restored != state || BlockItemForState(state) != itemID || !IsWoodSignBlock(state) {
					t.Fatalf("wall hanging sign state %d roundtrip item=%d facing=%d wet=%v name=%s/%s restored=%d", state, gotItem, gotFacing, gotWet, name, wantName, restored)
				}
			}
		}
	}
}
