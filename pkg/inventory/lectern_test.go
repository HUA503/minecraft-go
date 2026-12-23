package inventory

import "testing"

func TestLecternCatalogPlacementSaveIdentityAndCrafting(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemLectern)
	if !ok || definition.Name != "minecraft:lectern" || definition.Category != CreativeFunctional || !IsPlaceableBlock(ItemLectern) {
		t.Fatalf("lectern definition=%+v present=%t placeable=%t", definition, ok, IsPlaceableBlock(ItemLectern))
	}
	if registryName, ok := ItemRegistryName(ItemLectern); !ok || registryName != "minecraft:lectern" {
		t.Fatalf("lectern registry=(%q,%t)", registryName, ok)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeFunctional) {
		found = found || item.ID == ItemLectern
	}
	if !found {
		t.Fatal("lectern is missing from the Functional creative tab")
	}
	name, props, ok := BlockStateNBT(ItemLectern)
	if !ok || name != "minecraft:lectern" {
		t.Fatalf("lectern palette=(%q,%v,%t)", name, props, ok)
	}
	if restored, ok := BlockStateFromNBT(name, props); !ok || restored != LecternBlockState(LecternFacingNorth) {
		t.Fatalf("lectern palette round trip=(%d,%t)", restored, ok)
	}
	if boxes, ok := BlockCollisionBoxes(ItemLectern); !ok || len(boxes) != 4 {
		t.Fatalf("lectern model/collision boxes=(%+v,%t), want four partial boxes", boxes, ok)
	}
	grid := []int32{ItemOakSlab, ItemOakSlab, ItemOakSlab, ItemAir, 47, ItemAir, ItemAir, ItemOakSlab, ItemAir}
	if got, ok := NewCraftingManager().MatchCrafting(grid, 3); !ok || got != (ItemStack{ItemID: ItemLectern, Count: 1}) {
		t.Fatalf("lectern crafting=(%+v,%t)", got, ok)
	}
	for facing := LecternFacingNorth; facing <= LecternFacingWest; facing++ {
		state := LecternBlockState(facing)
		if got := BlockItemForState(state); got != ItemLectern {
			t.Fatalf("lectern state %d maps to item %d", state, got)
		}
		name, props, valid := BlockStateNBT(state)
		if !valid || name != "minecraft:lectern" || props["facing"] != [...]string{"north", "east", "south", "west"}[facing] {
			t.Fatalf("lectern state palette=%q %v valid=%t", name, props, valid)
		}
		if roundTrip, valid := BlockStateFromNBT(name, props); !valid || roundTrip != state {
			t.Fatalf("lectern facing round trip=(%d,%t), want %d", roundTrip, valid, state)
		}
		boxes, valid := BlockCollisionBoxes(state)
		if !valid || len(boxes) != 4 {
			t.Fatalf("lectern facing %d shape=(%v,%t)", facing, boxes, valid)
		}
	}
}
