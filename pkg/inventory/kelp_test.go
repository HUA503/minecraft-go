package inventory

import "testing"

func TestKelpIsNaturalPlaceableAquaticFoliage(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemKelp)
	if !ok || definition.Name != "minecraft:kelp" || definition.Category != CreativeNatural || definition.DropRuntimeID != ItemKelp || definition.TextureItem != "kelp" {
		t.Fatalf("kelp definition = %+v, present=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemKelp) || !IsKelp(ItemKelp) || !IsExtendedFoliage(ItemKelp) || !IsReplaceableBlock(ItemKelp) || !IsDecorativePlantBlock(ItemKelp) {
		t.Fatal("kelp is missing placeable, foliage, replaceable or aquatic plant traits")
	}
	if got := SearchCreativeCatalog(CreativeNatural, "minecraft:kelp"); len(got) != 1 || got[0].ID != ItemKelp {
		t.Fatalf("Natural kelp catalog search = %#v", got)
	}
}
