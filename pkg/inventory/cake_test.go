package inventory

import (
	"strconv"
	"testing"
)

func TestCakeStatesGeometryAndNBT(t *testing.T) {
	for bites := 0; bites <= 6; bites++ {
		state := CakeBlockState(bites)
		gotBites, ok := CakeStateProperties(state)
		if !ok || gotBites != bites || BlockItemForState(state) != ItemCake || BlockTextureForState(state) != state {
			t.Fatalf("cake state %d properties=%d,%v item=%d texture=%d", state, gotBites, ok, BlockItemForState(state), BlockTextureForState(state))
		}
		if min, max := BlockDropCountRange(state); min != 0 || max != 0 {
			t.Fatalf("cake bite %d drop range=%d..%d, want no drop", bites, min, max)
		}
		box, ok := CakeModelBox(bites)
		if !ok || box.MinX != float32(1+2*bites)/16 || box.MaxX != 15.0/16 || box.MinZ != 1.0/16 || box.MaxY != 7.0/8 || box.MaxZ != 15.0/16 {
			t.Fatalf("cake bite %d model box=%+v, valid=%v", bites, box, ok)
		}
		name, properties, ok := BlockStateNBT(state)
		if !ok || name != "minecraft:cake" || properties["bites"] != strconv.Itoa(bites) {
			t.Fatalf("cake bite %d NBT = %q %v valid=%v", bites, name, properties, ok)
		}
		restored, ok := BlockStateFromNBT(name, properties)
		if !ok || restored != state {
			t.Fatalf("cake bite %d restored state=%d valid=%v", bites, restored, ok)
		}
	}
	if _, ok := BlockStateFromNBT("minecraft:cake", map[string]string{"bites": "7"}); ok {
		t.Fatal("accepted cake state with more than six bites")
	}
	if CakeBlockState(7) != 0 {
		t.Fatal("invalid cake bite count did not return air")
	}
	item, ok := ExtendedBlockByID(ItemCake)
	if !ok || item.Name != "minecraft:cake" || item.TextureTop != "cake_top" || item.TextureSide != "cake_side" || item.TextureBottom != "cake_bottom" || !item.DropsNothing || !IsPlaceableBlock(ItemCake) {
		t.Fatalf("cake block definition=%+v valid=%v placeable=%v", item, ok, IsPlaceableBlock(ItemCake))
	}
	found := false
	for _, entry := range CreativeCatalog(CreativeFood) {
		if entry.ID == ItemCake {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("cake missing from creative food tab")
	}
}

func TestCakeCraftingReturnsEmptyBuckets(t *testing.T) {
	grid := []int32{
		ItemMilkBucket, ItemMilkBucket, ItemMilkBucket,
		ItemSugar, 344, ItemSugar,
		ItemWheat, ItemWheat, ItemWheat,
	}
	output, remainders, ok := NewCraftingManager().MatchCraftingWithRemainders(grid, 3)
	if !ok || output != (ItemStack{ItemID: ItemCake, Count: 1}) {
		t.Fatalf("cake recipe output=%+v matched=%v", output, ok)
	}
	for slot, item := range grid {
		if item == ItemMilkBucket && remainders[slot] != ItemBucket {
			t.Fatalf("milk bucket slot %d remainder=%d, want empty bucket", slot, remainders[slot])
		}
	}
}
