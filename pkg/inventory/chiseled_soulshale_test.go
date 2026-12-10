package inventory

import "testing"

func TestChiseledSoulshaleIsCreativePlaceableAndSaveable(t *testing.T) {
	block, ok := ExtendedBlockByID(ItemChiseledSoulshale)
	if !ok {
		t.Fatal("chiseled soulshale is not registered")
	}
	if block.Name != "minecraft:chiseled_soulshale" || block.Category != CreativeBlocks {
		t.Fatalf("block registration = (%q, category %d), want minecraft:chiseled_soulshale in Creative Blocks", block.Name, block.Category)
	}
	if block.TextureTop != "chiseled_soulshale" || block.TextureBottom != block.TextureTop || block.TextureSide != block.TextureTop || block.TextureItem != block.TextureTop {
		t.Fatalf("block textures are inconsistent: %+v", block)
	}
	if block.DropRuntimeID != ItemChiseledSoulshale || BlockItemForState(ItemChiseledSoulshale) != ItemChiseledSoulshale {
		t.Fatal("block must drop and place as its own item")
	}
	if CreativeItemDisplayName(ItemChiseledSoulshale) != "雕纹灵魂页岩" {
		t.Fatalf("display name = %q", CreativeItemDisplayName(ItemChiseledSoulshale))
	}
	found := false
	for _, item := range CreativeCatalog(CreativeBlocks) {
		if item.ID == ItemChiseledSoulshale {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("block is missing from Creative Blocks")
	}
	name, properties, ok := BlockStateNBT(ItemChiseledSoulshale)
	if !ok || name != block.Name || len(properties) != 0 {
		t.Fatalf("NBT identity = (%q, %v, %v)", name, properties, ok)
	}
	state, ok := BlockStateFromNBT(name, properties)
	if !ok || state != ItemChiseledSoulshale {
		t.Fatalf("NBT round trip = (%d, %v), want (%d, true)", state, ok, ItemChiseledSoulshale)
	}
}
