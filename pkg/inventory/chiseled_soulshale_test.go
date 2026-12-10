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

func TestJava264ConstructionBlocksAreRegisteredAndSaveable(t *testing.T) {
	cases := []struct {
		id   int32
		name string
	}{
		{ItemPackedIceBricks, "minecraft:packed_ice_bricks"},
		{ItemSnowBricks, "minecraft:snow_bricks"},
		{ItemPolishedCalcite, "minecraft:polished_calcite"},
		{ItemPolishedCalciteBricks, "minecraft:polished_calcite_bricks"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			block, ok := ExtendedBlockByID(tc.id)
			if !ok || block.Name != tc.name || block.Category != CreativeBlocks {
				t.Fatalf("block registration = (%+v, %t)", block, ok)
			}
			if block.DropRuntimeID != tc.id || BlockItemForState(tc.id) != tc.id {
				t.Fatalf("block item/drop mapping is invalid: %+v", block)
			}
			name, properties, ok := BlockStateNBT(tc.id)
			if !ok || name != tc.name || len(properties) != 0 {
				t.Fatalf("NBT identity = (%q, %v, %t)", name, properties, ok)
			}
			state, ok := BlockStateFromNBT(name, properties)
			if !ok || state != tc.id {
				t.Fatalf("NBT round trip = (%d, %t), want %d", state, ok, tc.id)
			}
		})
	}
}
