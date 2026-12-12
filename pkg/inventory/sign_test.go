package inventory

import "testing"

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
	if SignPlacementState(FirstSignItem+1, 0, 0, 1, 0, false) != 0 {
		t.Fatal("hanging sign was incorrectly accepted by standing/wall placement")
	}
}
