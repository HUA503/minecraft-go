package inventory

import "testing"

func TestSuspiciousGravelCreativeBlockRegistration(t *testing.T) {
	definition, ok := ExtendedBlockByID(ItemSuspiciousGravel)
	if !ok || definition.Name != "minecraft:suspicious_gravel" || definition.Category != CreativeFunctional || definition.DropRuntimeID != 13 {
		t.Fatalf("suspicious gravel definition=%+v found=%v", definition, ok)
	}
	if definition.Hardness != 0.25 || definition.HarvestTool != ToolShovel {
		t.Fatalf("suspicious gravel mining properties=%+v", definition)
	}
	if got := ExtendedBlockItemTextureName(ItemSuspiciousGravel); got != "suspicious_gravel_0" {
		t.Fatalf("suspicious gravel item texture=%q", got)
	}
	if got, ok := ItemRegistryName(ItemSuspiciousGravel); !ok || got != "minecraft:suspicious_gravel" {
		t.Fatalf("suspicious gravel registry name=(%q,%t)", got, ok)
	}
	if got := SearchCreativeCatalog(CreativeFunctional, "suspicious gravel"); len(got) != 1 || got[0].ID != ItemSuspiciousGravel {
		t.Fatalf("Functional suspicious gravel search results=%+v", got)
	}
	if !IsPlaceableBlock(ItemSuspiciousGravel) {
		t.Fatal("suspicious gravel is not placeable")
	}
	name, properties, ok := BlockStateNBT(ItemSuspiciousGravel)
	if !ok || name != "minecraft:suspicious_gravel" || len(properties) != 0 {
		t.Fatalf("suspicious gravel block-state NBT=(%q,%v,%t)", name, properties, ok)
	}
	if state, ok := BlockStateFromNBT(name, properties); !ok || state != ItemSuspiciousGravel {
		t.Fatalf("suspicious gravel NBT decoded as (%d,%t)", state, ok)
	}
}
