package inventory

import (
	"fmt"
	"testing"
)

// expectedCreativeCatalogSize tracks items intentionally implemented and
// surfaced in the local creative search catalog.
const expectedCreativeCatalogSize = 1081

func TestCreativeCatalogHasUniqueRegistryItems(t *testing.T) {
	for _, category := range []CreativeCategory{
		CreativeAll, CreativeBlocks, CreativeDecoration, CreativeNatural, CreativeFunctional,
		CreativeRedstone, CreativeTools, CreativeCombat, CreativeFood, CreativeMaterials, CreativeSpawnEggs,
	} {
		seen := make(map[string]int32)
		for _, item := range CreativeCatalog(category) {
			name := creativeItemRegistryName(item.ID)
			if previous, exists := seen[name]; exists {
				t.Errorf("creative category %d repeats %s as runtime IDs %d and %d", category, name, previous, item.ID)
			}
			seen[name] = item.ID
		}
	}
}

func TestCreativeDisplayNamesResolveLegacyAliases(t *testing.T) {
	for _, id := range []int32{37, 38, 150, 159, 168} {
		if got := CreativeItemDisplayName(id); got == "" || got == fmt.Sprintf("物品 #%d", id) {
			t.Errorf("legacy alias %d has no canonical display name: %q", id, got)
		}
	}
}

func TestCreativeDisplayNameLookupDoesNotRebuildCatalog(t *testing.T) {
	if got := CreativeItemDisplayName(ItemStone); got != "石头" {
		t.Fatalf("stone display name = %q, want 石头", got)
	}
	allocations := testing.AllocsPerRun(100, func() {
		if got := CreativeItemDisplayName(ItemStone); got != "石头" {
			t.Fatalf("stone display name = %q, want 石头", got)
		}
	})
	if allocations != 0 {
		t.Fatalf("cached display-name lookup allocated %.2f objects per call, want 0", allocations)
	}
}
