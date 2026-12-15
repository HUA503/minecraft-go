package inventory

import "testing"

func TestBellCatalogAndStateNBT(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemBell)
	if !ok || definition.Name != "minecraft:bell" || definition.TextureItem != "bell" {
		t.Fatalf("bell registry definition=%+v valid=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemBell) || BlockItemForState(ItemBell) != ItemBell {
		t.Fatal("bell is not registered as a placeable block")
	}
	for _, category := range []CreativeCategory{CreativeFunctional, CreativeRedstone} {
		found := false
		for _, item := range CreativeCatalog(category) {
			if item.ID == ItemBell && creativeItemRegistryName(item.ID) == "minecraft:bell" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("bell missing from creative category %d", category)
		}
	}
	facingNames := [...]string{"north", "east", "south", "west"}
	attachmentNames := [...]string{"floor", "ceiling", "single_wall", "double_wall"}
	seen := make(map[int32]bool)
	for attachment := BellAttachmentFloor; attachment <= BellAttachmentDoubleWall; attachment++ {
		for facing := BellFacingNorth; facing <= BellFacingWest; facing++ {
			for _, powered := range []bool{false, true} {
				state := BellBlockState(facing, attachment, powered)
				if seen[state] {
					t.Errorf("bell state ID collision at %d", state)
				}
				seen[state] = true
				gotFacing, gotAttachment, gotPowered, valid := BellStateProperties(state)
				if !valid || gotFacing != facing || gotAttachment != attachment || gotPowered != powered {
					t.Errorf("state %d properties=(%d,%d,%v,%v)", state, gotFacing, gotAttachment, gotPowered, valid)
				}
				name, props, valid := BlockStateNBT(state)
				if !valid || name != "minecraft:bell" || props["facing"] != facingNames[facing] || props["attachment"] != attachmentNames[attachment] || props["powered"] != map[bool]string{true: "true", false: "false"}[powered] {
					t.Errorf("state %d NBT=(%s,%v,%v)", state, name, props, valid)
				}
				if restored, valid := BlockStateFromNBT(name, props); !valid || restored != state {
					t.Errorf("state %d restored as %d (%v)", state, restored, valid)
				}
			}
		}
	}
	if len(seen) != int(bellStateCount) {
		t.Fatalf("generated %d bell states, want %d", len(seen), bellStateCount)
	}
}

func TestBellPlacementFaceAndYaw(t *testing.T) {
	tests := []struct {
		face       [3]int32
		yaw        float64
		facing     BellFacing
		attachment BellAttachment
	}{
		{face: [3]int32{0, 1, 0}, yaw: 0, facing: BellFacingNorth, attachment: BellAttachmentFloor},
		{face: [3]int32{0, -1, 0}, yaw: 90, facing: BellFacingWest, attachment: BellAttachmentCeiling},
		{face: [3]int32{-1, 0, 0}, facing: BellFacingEast, attachment: BellAttachmentSingleWall},
		{face: [3]int32{1, 0, 0}, facing: BellFacingWest, attachment: BellAttachmentSingleWall},
		{face: [3]int32{0, 0, -1}, facing: BellFacingSouth, attachment: BellAttachmentSingleWall},
		{face: [3]int32{0, 0, 1}, facing: BellFacingNorth, attachment: BellAttachmentSingleWall},
	}
	for _, test := range tests {
		state := BellPlacementState(test.face[0], test.face[1], test.face[2], test.yaw)
		facing, attachment, powered, ok := BellStateProperties(state)
		if !ok || facing != test.facing || attachment != test.attachment || powered {
			t.Errorf("face=%v state=(%d,%d,%v,%v), want facing=%d attachment=%d unpowered", test.face, facing, attachment, powered, ok, test.facing, test.attachment)
		}
	}
	if state := BellPlacementState(0, 0, 0, 0); state != 0 {
		t.Fatalf("invalid face produced bell state %d", state)
	}
}

func TestBellModelBoxesStayInsideBlock(t *testing.T) {
	for attachment := BellAttachmentFloor; attachment <= BellAttachmentDoubleWall; attachment++ {
		for facing := BellFacingNorth; facing <= BellFacingWest; facing++ {
			boxes, ok := BellModelBoxes(BellBlockState(facing, attachment, false))
			if !ok || len(boxes) < 2 {
				t.Fatalf("facing=%d attachment=%d boxes=%v valid=%v", facing, attachment, boxes, ok)
			}
			for _, box := range boxes {
				if box.MinX < 0 || box.MinY < 0 || box.MinZ < 0 || box.MaxX > 1 || box.MaxY > 1 || box.MaxZ > 1 {
					t.Errorf("facing=%d attachment=%d box outside cell: %+v", facing, attachment, box)
				}
			}
		}
	}
}

func TestWallBellBracketsFaceTheirSupport(t *testing.T) {
	tests := []struct {
		facing BellFacing
		check  func(BlockBox) bool
	}{
		{BellFacingNorth, func(box BlockBox) bool { return box.MinZ == 0 && box.MaxZ == 4.0/16 }},
		{BellFacingEast, func(box BlockBox) bool { return box.MinX == 12.0/16 && box.MaxX == 1 }},
		{BellFacingSouth, func(box BlockBox) bool { return box.MinZ == 12.0/16 && box.MaxZ == 1 }},
		{BellFacingWest, func(box BlockBox) bool { return box.MinX == 0 && box.MaxX == 4.0/16 }},
	}
	for _, test := range tests {
		boxes, ok := BellModelBoxes(BellBlockState(test.facing, BellAttachmentSingleWall, false))
		if !ok || len(boxes) != 2 || !test.check(boxes[1]) {
			t.Errorf("facing %d bracket=%+v valid=%v does not sit on the support-facing edge", test.facing, boxes, ok)
		}
	}
}
