package inventory

import "testing"

func TestCobwebIsAvailableAsNaturalPlaceableFoliage(t *testing.T) {
	if !IsPlaceableBlock(ItemCobweb) || !IsExtendedFoliage(ItemCobweb) {
		t.Fatal("cobweb is not registered as placeable passable foliage")
	}
	if got := creativeItemRegistryName(ItemCobweb); got != "minecraft:cobweb" {
		t.Fatalf("cobweb registry name = %q", got)
	}
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == ItemCobweb {
			return
		}
	}
	t.Fatal("cobweb is missing from the Natural creative catalog")
}
