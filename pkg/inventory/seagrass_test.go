package inventory

import "testing"

func TestSeagrassNaturalDefinitionAndPlantTraits(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemSeagrass)
	if !ok || definition.Name != "minecraft:seagrass" || definition.Category != CreativeNatural || definition.DropRuntimeID != ItemSeagrass {
		t.Fatalf("seagrass definition = %+v, present=%v", definition, ok)
	}
	if !IsPlaceableBlock(ItemSeagrass) || !IsSeagrass(ItemSeagrass) || !IsExtendedFoliage(ItemSeagrass) || !IsReplaceableBlock(ItemSeagrass) || !IsDecorativePlantBlock(ItemSeagrass) {
		t.Fatal("seagrass is missing placeable, foliage, replaceable or decorative plant traits")
	}
	if got := SearchCreativeCatalog(CreativeNatural, "minecraft:seagrass"); len(got) != 1 || got[0].ID != ItemSeagrass {
		t.Fatalf("Natural seagrass catalog search = %#v", got)
	}
}
