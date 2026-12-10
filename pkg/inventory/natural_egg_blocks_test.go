package inventory

import (
	"testing"
)

func TestModernNaturalEggBlockCatalogAndPersistence(t *testing.T) {
	for _, tc := range []struct {
		id       int32
		name     string
		texture  string
		stackMax int
	}{
		{ItemFrogspawn, "minecraft:frogspawn", "frogspawn", 64},
		{ItemSnifferEgg, "minecraft:sniffer_egg", "sniffer_egg", 1},
		{ItemDriedGhast, "minecraft:dried_ghast", "dried_ghast_hydration_0_north", 64},
	} {
		definition, ok := ExtendedBlockByID(tc.id)
		if !ok || definition.Name != tc.name || definition.TextureItem != tc.texture || definition.Category != CreativeNatural || !IsPlaceableBlock(tc.id) {
			t.Errorf("Natural block %s definition=%+v found=%v placeable=%v", tc.name, definition, ok, IsPlaceableBlock(tc.id))
		}
		if got := GetMaxStackSize(tc.id); got != tc.stackMax {
			t.Errorf("%s max stack=%d, want %d", tc.name, got, tc.stackMax)
		}
		if results := SearchCreativeCatalog(CreativeNatural, tc.name); len(results) != 1 || results[0].ID != tc.id {
			t.Errorf("Natural catalog lookup for %s = %+v", tc.name, results)
		}
		name, properties, valid := BlockStateNBT(tc.id)
		if !valid || name != tc.name || len(properties) != 0 {
			t.Errorf("%s serializes as (%q, %v, %v), want name with no local properties", tc.name, name, properties, valid)
		}
		decoded, valid := BlockStateFromNBT(name, properties)
		if !valid || decoded != tc.id {
			t.Errorf("%s persistence round trip produced state %d, valid=%v", tc.name, decoded, valid)
		}
	}
}

func TestFrogspawnAndSnifferEggShapes(t *testing.T) {
	frogspawn, ok := BlockCollisionBoxes(ItemFrogspawn)
	if !ok || len(frogspawn) != 1 || frogspawn[0].MaxY != 2.0/16 || frogspawn[0].MinX != 0 || frogspawn[0].MaxX != 1 {
		t.Fatalf("frogspawn outline=%+v present=%v", frogspawn, ok)
	}
	if boxes, ok := BlockCollisionBoxes(ItemSnifferEgg); !ok || len(boxes) != 1 || boxes[0].MaxY != 12.0/16 || boxes[0].MinX != 1.0/16 || boxes[0].MaxX != 15.0/16 {
		t.Fatalf("sniffer egg outline=%+v present=%v", boxes, ok)
	}
}
