package inventory

import "testing"

func TestSporeBlossomNaturalCatalogAndHangingPlantProperties(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemSporeBlossom)
	if !ok || definition.Name != "minecraft:spore_blossom" || definition.TextureItem != "spore_blossom" || definition.Category != CreativeNatural {
		t.Fatalf("spore blossom definition = %+v, found=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemSporeBlossom) || !IsSporeBlossom(ItemSporeBlossom) || !IsExtendedFoliage(ItemSporeBlossom) || !IsReplaceableBlock(ItemSporeBlossom) {
		t.Fatal("spore blossom is missing placeable, foliage, or replaceable block behavior")
	}
	found := false
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == ItemSporeBlossom && item.Name == "孢子花" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("spore blossom is absent from the Natural creative tab")
	}
}
