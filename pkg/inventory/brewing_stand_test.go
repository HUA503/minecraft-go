package inventory

import "testing"

func TestBrewingStandCreativeRecipeAndBlockIdentity(t *testing.T) {
	matches := SearchCreativeCatalog(CreativeFunctional, "minecraft:brewing_stand")
	if len(matches) != 1 || matches[0].ID != ItemBrewingStand || matches[0].Name != "酿造台" {
		t.Fatalf("brewing stand creative entry = %+v", matches)
	}
	definition, ok := ExtendedBlockByID(ItemBrewingStand)
	if !ok || definition.Name != "minecraft:brewing_stand" || definition.TextureItem != "brewing_stand" || !IsPlaceableBlock(ItemBrewingStand) {
		t.Fatalf("brewing stand definition = %+v, found=%v", definition, ok)
	}
	name, properties, ok := BlockStateNBT(ItemBrewingStand)
	if !ok || name != "minecraft:brewing_stand" || len(properties) != 0 {
		t.Fatalf("brewing stand block state = %q %v %v", name, properties, ok)
	}
	if state, ok := BlockStateFromNBT(name, properties); !ok || state != ItemBrewingStand {
		t.Fatalf("brewing stand block state round trip = %d, %v", state, ok)
	}
	grid := []int32{ItemAir, ItemBlazeRod, ItemAir, ItemCobblestone, ItemCobblestone, ItemCobblestone, ItemAir, ItemAir, ItemAir}
	if got, ok := NewCraftingManager().MatchCrafting(grid, 3); !ok || got != (ItemStack{ItemID: ItemBrewingStand, Count: 1}) {
		t.Fatalf("brewing stand recipe = %+v, matched=%v", got, ok)
	}
}
