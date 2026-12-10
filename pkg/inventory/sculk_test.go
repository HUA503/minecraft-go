package inventory

import "testing"

func TestSculkBlockIsCataloguedAndUsesVanillaBlockIdentity(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemSculk)
	if !ok || definition.Name != "minecraft:sculk" || definition.Category != CreativeNatural {
		t.Fatalf("sculk block definition = %+v, found=%v", definition, ok)
	}
	if definition.Hardness != 0.6 || definition.HarvestTool != ToolHoe || !definition.DropsNothing {
		t.Fatalf("sculk block mining definition = %+v", definition)
	}
	if !IsPlaceableBlock(ItemSculk) || GetMaxStackSize(ItemSculk) != 64 {
		t.Fatal("sculk should be a stackable placeable block")
	}
	if got := ExtendedBlockItemTextureName(ItemSculk); got != "sculk" {
		t.Fatalf("sculk item texture = %q", got)
	}
	if matches := SearchCreativeCatalog(CreativeNatural, "minecraft:sculk"); len(matches) != 1 || matches[0].ID != ItemSculk {
		t.Fatalf("sculk Natural catalog search = %#v", matches)
	}
	name, properties, encoded := BlockStateNBT(ItemSculk)
	if !encoded || name != "minecraft:sculk" || len(properties) != 0 {
		t.Fatalf("sculk block NBT = %q %v, encoded=%v", name, properties, encoded)
	}
	decoded, decodedOK := BlockStateFromNBT(name, properties)
	if !decodedOK || decoded != ItemSculk {
		t.Fatalf("sculk NBT round trip = %d/%v, want %d", decoded, decodedOK, ItemSculk)
	}
}
