package inventory

import "testing"

func TestCampfireItemsStatesAndNBT(t *testing.T) {
	for _, itemID := range []int32{ItemCampfire, ItemSoulCampfire} {
		name, ok := ItemRegistryName(itemID)
		if !ok || name != map[int32]string{ItemCampfire: "minecraft:campfire", ItemSoulCampfire: "minecraft:soul_campfire"}[itemID] {
			t.Fatalf("item %d registry name=%q valid=%v", itemID, name, ok)
		}
		if matches := SearchCreativeCatalog(CreativeFunctional, name); len(matches) != 1 || matches[0].ID != itemID {
			t.Fatalf("creative result for %s: %#v", name, matches)
		}
		for facing := CampfireFacingNorth; facing <= CampfireFacingWest; facing++ {
			for _, flags := range [][3]bool{{false, false, false}, {true, false, false}, {false, true, false}, {false, false, true}, {true, true, false}} {
				state := CampfireBlockState(itemID, facing, flags[0], flags[1], flags[2])
				gotItem, gotFacing, lit, signal, water, valid := CampfireStateProperties(state)
				if !valid || gotItem != itemID || gotFacing != facing || lit != flags[0] || signal != flags[1] || water != flags[2] {
					t.Fatalf("state round trip failed: item=%d face=%d flags=%v state=%d got=%d/%d/%t/%t/%t/%t", itemID, facing, flags, state, gotItem, gotFacing, lit, signal, water, valid)
				}
				name, props, ok := CampfireStateNBT(state)
				if !ok {
					t.Fatalf("state %d has no NBT representation", state)
				}
				decoded, ok := BlockStateFromNBT(name, props)
				if !ok || decoded != state {
					t.Fatalf("NBT round trip %s %#v => %d, %v; want %d", name, props, decoded, ok, state)
				}
			}
		}
	}
	if CampfireBlockState(ItemCampfire, CampfireFacingNorth, true, false, true) != 0 || IsCampfireState(CampfireStateBase+7) {
		t.Fatal("invalid lit+waterlogged state accepted")
	}
}

func TestCampfireCollisionAndDrops(t *testing.T) {
	state := CampfireBlockState(ItemCampfire, CampfireFacingEast, true, false, false)
	boxes, ok := BlockCollisionBoxes(state)
	minDrop, maxDrop := BlockDropCountRange(state)
	if !ok || len(boxes) != 1 || boxes[0].MaxY != 7.0/16 || BlockItemForState(state) != ItemCampfire || minDrop != 1 || maxDrop != 1 {
		t.Fatalf("campfire shape/drop mapping: %#v %v drops=%d..%d", boxes, ok, minDrop, maxDrop)
	}
}

func TestCampfireCookingUsesFourIndependentThirtySecondSlots(t *testing.T) {
	var campfire CampfireBlockEntity
	foods := []int32{ItemRawPorkchop, ItemRawBeef, ItemRawChicken, ItemPotato, ItemCod}
	for slot, food := range foods[:4] {
		if got, ok := campfire.InsertOne(ItemStack{ItemID: food, Count: 2}); !ok || got != slot {
			t.Fatalf("insert food %d => slot %d, %v", food, got, ok)
		}
	}
	if _, ok := campfire.InsertOne(ItemStack{ItemID: foods[4], Count: 1}); ok {
		t.Fatal("fifth item inserted into a full campfire")
	}
	for tick := 0; tick < CampfireCookTime-1; tick++ {
		if cooked := campfire.Tick(true); len(cooked) != 0 {
			t.Fatalf("food cooked after %d ticks", tick+1)
		}
	}
	cooked := campfire.Tick(true)
	want := []int32{ItemCookedPorkchop, ItemSteak, ItemCookedChicken, ItemBakedPotato}
	if len(cooked) != len(want) {
		t.Fatalf("cooked outputs=%v, want %v", cooked, want)
	}
	for index := range want {
		if cooked[index].ItemID != want[index] || cooked[index].Count != 1 {
			t.Errorf("output %d=%+v, want item %d", index, cooked[index], want[index])
		}
	}
}
