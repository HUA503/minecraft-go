package inventory

import "testing"

func TestBuddingAmethystCreativeDefinitionAndBlockStateIdentity(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemBuddingAmethyst)
	if !ok || definition.Name != "minecraft:budding_amethyst" {
		t.Fatalf("budding amethyst definition = %+v, found=%t", definition, ok)
	}
	if definition.Category != CreativeNatural || definition.Hardness != 1.5 || definition.HarvestTool != ToolPickaxe || !definition.RequiresHarvestTool || !definition.DropsNothing {
		t.Fatalf("budding amethyst mining/category definition = %+v", definition)
	}
	if !IsPlaceableBlock(ItemBuddingAmethyst) || GetMaxStackSize(ItemBuddingAmethyst) != 64 {
		t.Fatal("budding amethyst is not a normal 64-stack placeable block item")
	}
	if minDrop, maxDrop := BlockDropCountRange(ItemBuddingAmethyst); minDrop != 0 || maxDrop != 0 {
		t.Fatalf("budding amethyst drops %d..%d items, want no drops", minDrop, maxDrop)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == ItemBuddingAmethyst && creativeItemRegistryName(item.ID) == "minecraft:budding_amethyst" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("budding amethyst is missing from the Natural creative tab")
	}
	name, properties, ok := BlockStateNBT(ItemBuddingAmethyst)
	if !ok || name != "minecraft:budding_amethyst" {
		t.Fatalf("block state identity = %q %v %t", name, properties, ok)
	}
	if decoded, ok := BlockStateFromNBT(name, properties); !ok || decoded != ItemBuddingAmethyst {
		t.Fatalf("block state round trip = %d, found=%t", decoded, ok)
	}
}
