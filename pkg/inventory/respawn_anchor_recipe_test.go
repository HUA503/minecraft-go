package inventory

import "testing"

func TestRespawnAnchorRecipe(t *testing.T) {
	manager := NewCraftingManager()
	cryingObsidian, ok := ExtendedBlockByName("minecraft:crying_obsidian")
	if !ok {
		t.Fatal("crying obsidian is not registered")
	}
	grid := []int32{
		cryingObsidian.RuntimeID, cryingObsidian.RuntimeID, cryingObsidian.RuntimeID,
		ItemGlowstoneBlock, ItemGlowstoneBlock, ItemGlowstoneBlock,
		cryingObsidian.RuntimeID, cryingObsidian.RuntimeID, cryingObsidian.RuntimeID,
	}
	if got, matched := manager.MatchCrafting(grid, 3); !matched || got != (ItemStack{ItemID: ItemRespawnAnchor, Count: 1}) {
		t.Fatalf("respawn anchor recipe = (%+v, %t), want one respawn anchor", got, matched)
	}

	wrongPattern := append([]int32(nil), grid...)
	wrongPattern[3], wrongPattern[6] = wrongPattern[6], wrongPattern[3]
	if got, matched := manager.MatchCrafting(wrongPattern, 3); matched {
		t.Fatalf("incorrect respawn anchor pattern matched: %+v", got)
	}
}
