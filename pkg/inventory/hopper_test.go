package inventory

import "testing"

func TestHopperStatesRegistryAndJavaNBT(t *testing.T) {
	name, ok := ItemRegistryName(ItemHopper)
	if !ok || name != "minecraft:hopper" || !IsPlaceableBlock(ItemHopper) {
		t.Fatalf("hopper registry name=%q valid=%v placeable=%v", name, ok, IsPlaceableBlock(ItemHopper))
	}
	for facing := HopperFacingDown; facing <= HopperFacingEast; facing++ {
		for _, enabled := range []bool{false, true} {
			state := HopperBlockState(facing, enabled)
			gotFacing, gotEnabled, valid := HopperStateProperties(state)
			if !valid || gotFacing != facing || gotEnabled != enabled || BlockItemForState(state) != ItemHopper || BlockTextureForState(state) != state {
				t.Fatalf("state %d decoded to facing=%d enabled=%v valid=%v", state, gotFacing, gotEnabled, valid)
			}
			name, props, valid := BlockStateNBT(state)
			if !valid || name != "minecraft:hopper" || props["facing"] != hopperFacingName(facing) || props["enabled"] != map[bool]string{true: "true", false: "false"}[enabled] {
				t.Fatalf("state %d NBT=(%q,%v,%v)", state, name, props, valid)
			}
			if restored, valid := BlockStateFromNBT(name, props); !valid || restored != state {
				t.Fatalf("state %d NBT roundtrip=(%d,%v)", state, restored, valid)
			}
		}
	}
	name, props, valid := BlockStateNBT(ItemHopper)
	if !valid || name != "minecraft:hopper" || props["facing"] != "down" || props["enabled"] != "true" {
		t.Fatalf("default hopper NBT=(%q,%v,%v)", name, props, valid)
	}
	for _, props := range []map[string]string{
		{"facing": "up", "enabled": "true"},
		{"facing": "down", "enabled": "yes"},
		{"facing": "north", "enabled": "true", "waterlogged": "false"},
	} {
		if _, valid := BlockStateFromNBT("minecraft:hopper", props); valid {
			t.Errorf("accepted invalid hopper properties %v", props)
		}
	}
}

func TestHopperPlacementAndCollisionShape(t *testing.T) {
	for _, tc := range []struct {
		name    string
		x, y, z int32
		want    int
	}{{"top face defaults downward", 0, 1, 0, HopperFacingDown}, {"north face feeds toward block", 0, 0, -1, HopperFacingSouth}, {"south face feeds toward block", 0, 0, 1, HopperFacingNorth}, {"west face feeds toward block", -1, 0, 0, HopperFacingEast}, {"east face feeds toward block", 1, 0, 0, HopperFacingWest}} {
		t.Run(tc.name, func(t *testing.T) {
			facing, enabled, ok := HopperStateProperties(HopperPlacementState(tc.x, tc.y, tc.z))
			if !ok || facing != tc.want || !enabled {
				t.Fatalf("placement state=(%d,%v,%v), want facing %d enabled", facing, enabled, ok, tc.want)
			}
		})
	}
	for facing := HopperFacingDown; facing <= HopperFacingEast; facing++ {
		boxes, ok := BlockCollisionBoxes(HopperBlockState(facing, true))
		if !ok || len(boxes) != 6 && facing == HopperFacingDown || len(boxes) != 7 && facing != HopperFacingDown {
			t.Fatalf("facing %d collision boxes=%d valid=%v", facing, len(boxes), ok)
		}
	}
}

func TestHopperInventoryMergesStacksAndTransfersSingleItems(t *testing.T) {
	hopper := NewHopperBlockEntity()
	if !hopper.InsertOne(ItemStack{ItemID: ItemWheatSeeds, Count: 4}) || !hopper.InsertOne(ItemStack{ItemID: ItemWheatSeeds, Count: 1}) {
		t.Fatal("hopper rejected a stack that should fit")
	}
	if got := hopper.Slots[0]; got.ItemID != ItemWheatSeeds || got.Count != 2 {
		t.Fatalf("hopper merged slot=%+v, want two seeds", got)
	}
	if got := hopper.TakeOne(0); got.ItemID != ItemWheatSeeds || got.Count != 1 || hopper.Slots[0].Count != 1 {
		t.Fatalf("hopper extracted %+v, remaining=%+v", got, hopper.Slots[0])
	}
	if !hopper.TakeOne(-1).IsEmpty() || !hopper.TakeOne(5).IsEmpty() {
		t.Fatal("invalid hopper slot did not return empty stack")
	}
}

func TestHopperQuickMovePreservesRemainders(t *testing.T) {
	hopper := NewHopperBlockEntity()
	inv := NewPlayerInventory()
	inv.Slots[0] = ItemStack{ItemID: ItemOakPlanks, Count: 60}
	for slot := 1; slot < len(inv.Slots); slot++ {
		inv.Slots[slot] = ItemStack{ItemID: ItemStone, Count: 64}
	}
	stack := ItemStack{ItemID: ItemOakPlanks, Count: 10}
	if moved := hopper.QuickMoveToHopper(&stack); moved != 10 || !stack.IsEmpty() {
		t.Fatalf("quick move into hopper moved=%d remainder=%+v", moved, stack)
	}
	if hopper.Slots[0] != (ItemStack{ItemID: ItemOakPlanks, Count: 10}) {
		t.Fatalf("hopper did not receive moved stack: %+v", hopper.Slots[0])
	}
	if moved := hopper.QuickMoveToPlayer(0, inv); moved != 4 {
		t.Fatalf("quick move to nearly full player stack moved=%d, want 4", moved)
	}
	if inv.Slots[0].Count != 64 || hopper.Slots[0].Count != 6 {
		t.Fatalf("quick move lost items: player=%+v hopper=%+v", inv.Slots[0], hopper.Slots[0])
	}
	inv.Slots[1] = ItemStack{}
	if moved := hopper.QuickMoveToPlayer(0, inv); moved != 6 || !hopper.Slots[0].IsEmpty() {
		t.Fatalf("quick move into empty inventory slot moved=%d remainder=%+v", moved, hopper.Slots[0])
	}

	bundle := ItemStack{ItemID: ItemBundle, Count: 1, BundleContents: [BundleCapacity]BundleContentStack{{ItemID: ItemDiamond, Count: 3}}, BundleContentCount: 1}
	if moved := hopper.QuickMoveToHopper(&bundle); moved != 1 || !bundle.IsEmpty() {
		t.Fatalf("hopper did not accept bundle: moved=%d stack=%+v", moved, bundle)
	}
	if got := hopper.TakeOne(0); got.ItemID != ItemBundle || got.BundleContentCount != 1 || got.BundleContents[0] != (BundleContentStack{ItemID: ItemDiamond, Count: 3}) {
		t.Fatalf("hopper did not preserve bundle contents: %+v", got)
	}
	invalidBundle := ItemStack{ItemID: ItemBundle, Count: 1, BundleContents: [BundleCapacity]BundleContentStack{{ItemID: ItemDiamond, Count: 255}}, BundleContentCount: 1}
	if moved := hopper.QuickMoveToHopper(&invalidBundle); moved != 0 || invalidBundle.IsEmpty() {
		t.Fatalf("hopper accepted malformed bundle: moved=%d stack=%+v", moved, invalidBundle)
	}
	if moved := hopper.QuickMoveToPlayer(-1, inv); moved != 0 {
		t.Fatalf("invalid hopper slot moved %d items", moved)
	}
}
