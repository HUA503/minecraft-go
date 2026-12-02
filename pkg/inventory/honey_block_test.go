package inventory

import "testing"

func TestHoneyBlockNaturalDefinition(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemHoneyBlock)
	if !ok || definition.Name != "minecraft:honey_block" || definition.Category != CreativeNatural || definition.DropRuntimeID != ItemHoneyBlock {
		t.Fatalf("honey block definition = %+v, present=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemHoneyBlock) || !IsHoneyBlock(ItemHoneyBlock) || IsExtendedFoliage(ItemHoneyBlock) || IsReplaceableBlock(ItemHoneyBlock) {
		t.Fatal("honey block is missing its placeable solid block behavior")
	}
	if got := SearchCreativeCatalog(CreativeNatural, "minecraft:honey_block"); len(got) != 1 || got[0].ID != ItemHoneyBlock {
		t.Fatalf("Natural honey block catalog search = %#v", got)
	}
}
