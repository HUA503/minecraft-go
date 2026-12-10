package inventory

import "testing"

func TestSmokerAndBlastFurnaceCreativeBlocksArePlaceable(t *testing.T) {
	for _, tc := range []struct {
		id   int32
		name string
		kind FurnaceKind
	}{
		{ItemSmoker, "minecraft:smoker", FurnaceSmoker},
		{ItemBlastFurnace, "minecraft:blast_furnace", FurnaceBlast},
	} {
		definition, ok := ExtendedBlockByID(tc.id)
		if !ok || definition.Name != tc.name || definition.DropRuntimeID != tc.id || definition.Category != CreativeFunctional {
			t.Fatalf("block definition for %s = %+v, found=%v", tc.name, definition, ok)
		}
		if !IsPlaceableBlock(tc.id) || !IsFurnaceBlock(tc.id) || FurnaceKindForBlock(tc.id) != tc.kind {
			t.Fatalf("block %s is not recognized as placeable furnace", tc.name)
		}
		if got := SearchCreativeCatalog(CreativeFunctional, tc.name); len(got) != 1 || got[0].ID != tc.id {
			t.Fatalf("creative search %s = %+v", tc.name, got)
		}
	}
}

func TestFurnaceVariantsRestrictRecipesAndCookInHalfTime(t *testing.T) {
	for _, tc := range []struct {
		name     string
		kind     FurnaceKind
		input    int32
		output   int32
		rejected int32
	}{
		{"smoker", FurnaceSmoker, ItemRawBeef, ItemSteak, ItemRawIron},
		{"blast furnace", FurnaceBlast, ItemRawIron, ItemIronIngot, ItemRawBeef},
	} {
		t.Run(tc.name, func(t *testing.T) {
			furnace := NewFurnaceBlockEntity()
			furnace.Kind = tc.kind
			furnace.CookTimeTotal = 100
			furnace.InputSlot = ItemStack{ItemID: tc.input, Count: 1}
			furnace.FuelSlot = ItemStack{ItemID: ItemCoal, Count: 1}
			for i := 0; i < 100; i++ {
				furnace.Tick()
			}
			if furnace.OutputSlot.ItemID != tc.output || furnace.OutputSlot.Count != 1 {
				t.Fatalf("after 100 ticks output = %+v, want item %d", furnace.OutputSlot, tc.output)
			}

			furnace.InputSlot = ItemStack{ItemID: tc.rejected, Count: 1}
			furnace.OutputSlot = ItemStack{}
			furnace.CookTimeProgress = 0
			furnace.BurnTimeRemaining = 0
			furnace.FuelSlot = ItemStack{ItemID: ItemCoal, Count: 1}
			for i := 0; i < 110; i++ {
				furnace.Tick()
			}
			if !furnace.OutputSlot.IsEmpty() || furnace.InputSlot.Count != 1 {
				t.Fatalf("variant accepted unsupported recipe: input=%+v output=%+v", furnace.InputSlot, furnace.OutputSlot)
			}
		})
	}
}

func TestLavaBucketFuelUsesFilledBucketAndReturnsEmptyBucket(t *testing.T) {
	if got := GetFuelBurnTime(ItemLavaBucket); got != 20000 {
		t.Fatalf("lava bucket burn time = %d, want 20000 ticks", got)
	}
	if got := GetFuelBurnTime(ItemBucket); got != 0 {
		t.Fatalf("empty bucket burn time = %d, want 0", got)
	}
	furnace := NewFurnaceBlockEntity()
	furnace.InputSlot = ItemStack{ItemID: ItemRawIron, Count: 1}
	furnace.FuelSlot = ItemStack{ItemID: ItemLavaBucket, Count: 1}
	furnace.Tick()
	if !furnace.IsBurning() || furnace.BurnTimeRemaining != 20000 {
		t.Fatalf("lava bucket failed to ignite: %+v", furnace)
	}
	if furnace.FuelSlot.ItemID != ItemBucket || furnace.FuelSlot.Count != 1 {
		t.Fatalf("lava bucket container was lost: fuel slot = %+v", furnace.FuelSlot)
	}
}
