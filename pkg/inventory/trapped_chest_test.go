package inventory

import "testing"

func TestTripwireHookAndTrappedChestRecipes(t *testing.T) {
	crafting := NewCraftingManager()
	hookGrid := make([]int32, 9)
	hookGrid[0], hookGrid[3], hookGrid[6] = ItemIronIngot, ItemStick, ItemOakPlanks
	if output, ok := crafting.MatchCrafting(hookGrid, 3); !ok || output != (ItemStack{ItemID: ItemTripwireHook, Count: 2}) {
		t.Fatalf("tripwire hook recipe = %+v, %t", output, ok)
	}
	trappedGrid := make([]int32, 9)
	trappedGrid[1], trappedGrid[8] = ItemChest, ItemTripwireHook
	if output, ok := crafting.MatchCrafting(trappedGrid, 3); !ok || output != (ItemStack{ItemID: ItemTrappedChest, Count: 1}) {
		t.Fatalf("trapped chest recipe = %+v, %t", output, ok)
	}
}
