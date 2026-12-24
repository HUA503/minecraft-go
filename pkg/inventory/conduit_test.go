package inventory

import "testing"

func TestConduitCatalogIdentityAndModel(t *testing.T) {
	definition, ok := ExtendedBlockByName("minecraft:conduit")
	if !ok || definition.RuntimeID != ItemConduit || definition.Category != CreativeFunctional || definition.TextureItem != "conduit" {
		t.Fatalf("conduit definition=%+v found=%t", definition, ok)
	}
	if !IsPlaceableBlock(ItemConduit) {
		t.Fatal("conduit is not placeable")
	}
	if name, props, ok := BlockStateNBT(ItemConduit); !ok || name != "minecraft:conduit" || len(props) != 0 {
		t.Fatalf("conduit NBT=%q %v %t", name, props, ok)
	}
	if state, ok := BlockStateFromNBT("minecraft:conduit", nil); !ok || state != ItemConduit {
		t.Fatalf("conduit NBT restore=%d %t", state, ok)
	}
	if got := len(ConduitModelBoxes()); got != 13 {
		t.Fatalf("conduit model boxes=%d, want 13", got)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeFunctional) {
		if item.ID == ItemConduit && creativeItemRegistryName(item.ID) == "minecraft:conduit" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("conduit missing from Functional creative catalog")
	}
}

func TestConduitCraftingRecipe(t *testing.T) {
	grid := []int32{
		ItemNautilusShell, ItemNautilusShell, ItemNautilusShell,
		ItemNautilusShell, ItemHeartOfTheSea, ItemNautilusShell,
		ItemNautilusShell, ItemNautilusShell, ItemNautilusShell,
	}
	if got, ok := NewCraftingManager().MatchCrafting(grid, 3); !ok || got != (ItemStack{ItemID: ItemConduit, Count: 1}) {
		t.Fatalf("conduit craft=%+v matched=%t", got, ok)
	}
}
