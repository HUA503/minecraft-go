package inventory

import (
	"fmt"
	"testing"
)

// expectedCreativeCatalogSize tracks items intentionally implemented and
// surfaced in the local creative search catalog.
const expectedCreativeCatalogSize = 1082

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
	foundFarmland := false
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == 60 && creativeItemRegistryName(item.ID) == "minecraft:farmland" {
			foundFarmland = true
			break
		}
	}
	if !foundFarmland {
		t.Fatal("farmland is missing from the Natural creative tab")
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

func TestCreativeCatalogPublicResultsDoNotExposeCachedStorage(t *testing.T) {
	items := CreativeCatalog(CreativeAll)
	if len(items) == 0 {
		t.Fatal("creative catalog is empty")
	}
	original := CreativeCatalogView(CreativeAll)[0]
	items[0].Name = "mutated"
	if got := CreativeCatalogView(CreativeAll)[0]; got != original {
		t.Fatalf("public catalog mutation changed cached view: got %+v, want %+v", got, original)
	}

	results := SearchCreativeCatalog(CreativeAll, "stone")
	if len(results) == 0 {
		t.Fatal("stone search returned no results")
	}
	results[0].Name = "mutated"
	if got := SearchCreativeCatalogView(CreativeAll, "stone")[0].Name; got == "mutated" {
		t.Fatal("public search mutation changed cached search results")
	}
}

func TestCreativeCatalogViewsAreCachedWithoutAllocations(t *testing.T) {
	CreativeCatalogView(CreativeAll)
	SearchCreativeCatalogView(CreativeAll, "stone")
	for name, lookup := range map[string]func() []CreativeItem{
		"catalog": func() []CreativeItem { return CreativeCatalogView(CreativeAll) },
		"search":  func() []CreativeItem { return SearchCreativeCatalogView(CreativeAll, "stone") },
	} {
		allocations := testing.AllocsPerRun(100, func() { _ = lookup() })
		if allocations != 0 {
			t.Errorf("cached %s view allocated %.2f objects per call, want 0", name, allocations)
		}
	}
}
