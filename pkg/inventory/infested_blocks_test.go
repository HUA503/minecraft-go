package inventory

import "testing"

func TestInfestedBlocksHaveCreativeIdentityHostTexturesAndNoDrops(t *testing.T) {
	blocks := []struct {
		name, texture string
		hardness      float64
	}{
		{"minecraft:infested_stone", "stone", 0.75},
		{"minecraft:infested_cobblestone", "cobblestone", 1.0},
		{"minecraft:infested_stone_bricks", "stone_bricks", 0.75},
		{"minecraft:infested_mossy_stone_bricks", "mossy_stone_bricks", 0.75},
		{"minecraft:infested_cracked_stone_bricks", "cracked_stone_bricks", 0.75},
		{"minecraft:infested_chiseled_stone_bricks", "chiseled_stone_bricks", 0.75},
		{"minecraft:infested_deepslate", "deepslate", 1.5},
	}
	for index, expected := range blocks {
		definition, ok := ExtendedBlockByName(expected.name)
		if !ok || definition.RuntimeID != 17300+int32(index) || definition.Category != CreativeFunctional || definition.TextureItem != expected.texture || !definition.DropsNothing || definition.Hardness != expected.hardness {
			t.Errorf("definition for %s = %+v, present=%v", expected.name, definition, ok)
			continue
		}
		if !IsPlaceableBlock(definition.RuntimeID) {
			t.Errorf("%s is not placeable", expected.name)
		}
		if !IsInfestedBlock(definition.RuntimeID) {
			t.Errorf("%s was not recognized as an infested block", expected.name)
		}
		if host, ok := InfestedHostBlock(definition.RuntimeID); !ok || host == definition.RuntimeID {
			t.Errorf("%s host block=(%d,%v), want a normal host block", expected.name, host, ok)
		} else if got, ok := InfestedVariantForHostBlock(host); !ok || got != definition.RuntimeID {
			t.Errorf("%s host %d maps back to (%d,%v), want infested block %d", expected.name, host, got, ok, definition.RuntimeID)
		}
		if got, ok := ItemRegistryName(definition.RuntimeID); !ok || got != expected.name {
			t.Errorf("runtime ID %d registry name=(%q,%v), want %q", definition.RuntimeID, got, ok, expected.name)
		}
		if got := CreativeItemDisplayName(definition.RuntimeID); got == "" || got == "物品 #0" {
			t.Errorf("%s has invalid localized display name %q", expected.name, got)
		}
		matches := SearchCreativeCatalog(CreativeFunctional, expected.name)
		if len(matches) != 1 || matches[0].ID != definition.RuntimeID {
			t.Errorf("Functional search %s = %+v", expected.name, matches)
		}
		registryName, properties, encoded := BlockStateNBT(definition.RuntimeID)
		state, decoded := BlockStateFromNBT(registryName, properties)
		if !encoded || !decoded || registryName != expected.name || state != definition.RuntimeID {
			t.Errorf("%s block state NBT round trip=(%q,%v,%d,%v), properties=%v", expected.name, registryName, encoded, state, decoded, properties)
		}
		if min, max := BlockDropCountRange(definition.RuntimeID); min != 0 || max != 0 {
			t.Errorf("%s drop range=(%d,%d), want no block item drops", expected.name, min, max)
		}
	}
}
