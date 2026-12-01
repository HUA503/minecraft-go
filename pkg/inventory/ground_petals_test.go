package inventory

import "testing"

func TestGroundPetalPlantsUseNaturalCatalogAndFlowerPlacementRules(t *testing.T) {
	for _, tc := range []struct {
		id   int32
		name string
		stem int32
	}{
		{ItemPinkPetals, "minecraft:pink_petals", PinkPetalsStemTextureID},
		{ItemWildflowers, "minecraft:wildflowers", WildflowersStemTextureID},
	} {
		definition, ok := ExtendedBlockByID(tc.id)
		if !ok || definition.Name != tc.name || definition.Category != CreativeNatural || definition.DropRuntimeID != tc.id {
			t.Errorf("ground petal block %d = %+v, found=%v", tc.id, definition, ok)
		}
		if !IsPlaceableBlock(tc.id) || !IsGroundPetalPlant(tc.id) || !IsSmallFlower(tc.id) || !IsReplaceableBlock(tc.id) {
			t.Errorf("ground petal block %d is missing placement, foliage, or replaceable behavior", tc.id)
		}
		if got := GroundPetalStemTextureID(tc.id); got != tc.stem {
			t.Errorf("ground petal stem texture %d = %d, want %d", tc.id, got, tc.stem)
		}
		found := false
		for _, item := range CreativeCatalog(CreativeNatural) {
			if item.ID == tc.id && creativeItemRegistryName(item.ID) == tc.name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("ground petal plant %s is absent from the Natural tab", tc.name)
		}
	}
}
