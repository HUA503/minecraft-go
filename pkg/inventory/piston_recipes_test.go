package inventory

import "testing"

func TestPistonAndStickyPistonRecipes(t *testing.T) {
	manager := NewCraftingManager()
	plankID := func(name string) int32 {
		definition, ok := ExtendedBlockByName("minecraft:" + name + "_planks")
		if !ok {
			t.Fatalf("missing %s planks", name)
		}
		return definition.RuntimeID
	}
	pistonGrid := []int32{
		plankID("spruce"), plankID("birch"), plankID("cherry"),
		ItemCobblestone, ItemIronIngot, ItemCobblestone,
		ItemCobblestone, ItemRedstoneDust, ItemCobblestone,
	}
	if got, ok := manager.MatchCrafting(pistonGrid, 3); !ok || got != (ItemStack{ItemID: ItemPiston, Count: 1}) {
		t.Fatalf("piston recipe = (%+v,%t), want one piston", got, ok)
	}
	stickyGrid := []int32{ItemSlimeBall, ItemAir, ItemPiston, ItemAir}
	if got, ok := manager.MatchCrafting(stickyGrid, 2); !ok || got != (ItemStack{ItemID: ItemStickyPiston, Count: 1}) {
		t.Fatalf("sticky piston recipe = (%+v,%t), want one sticky piston", got, ok)
	}
}
