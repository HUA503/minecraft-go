package inventory

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestGrindstoneRemovesNonCurseEnchantmentsAndResetsRepairCost(t *testing.T) {
	levels := nbt.NewCompound()
	levels.Put("minecraft:sharpness", &nbt.IntTag{Value: 4})
	levels.Put("minecraft:binding_curse", &nbt.IntTag{Value: 1})
	enchants := nbt.NewCompound()
	enchants.Put("levels", levels)
	components := nbt.NewCompound()
	components.Put("minecraft:enchantments", enchants)
	components.Put("minecraft:repair_cost", &nbt.IntTag{Value: 7})
	components.Put("minecraft:custom_name", &nbt.StringTag{Value: "test"})
	input := ItemStack{ItemID: ItemDiamondSword, Count: 1, Components: components}

	output, ok := GrindstoneResult(input, ItemStack{})
	if !ok {
		t.Fatal("expected disenchanted output")
	}
	if output.Components.GetInt("minecraft:repair_cost") != 0 {
		t.Fatal("repair cost was not cleared")
	}
	outEnchant, ok := output.Components.Get("minecraft:enchantments").(*nbt.CompoundTag)
	if !ok {
		t.Fatal("curse enchantment should remain")
	}
	outLevels, _ := outEnchant.Get("levels").(*nbt.CompoundTag)
	if outLevels.Get("minecraft:sharpness") != nil || outLevels.Get("minecraft:binding_curse") == nil {
		t.Fatal("expected sharpness removed and binding curse retained")
	}
	if input.Components.GetInt("minecraft:repair_cost") != 7 || levels.Get("minecraft:sharpness") == nil {
		t.Fatal("input components were mutated")
	}
	if output.Components.GetString("minecraft:custom_name") != "test" {
		t.Fatal("custom name was not preserved")
	}
}

func TestGrindstoneCombinesDurabilityAndRejectsInvalidInputs(t *testing.T) {
	first := ItemStack{ItemID: ItemDiamondPickaxe, Count: 1, Damage: 1000}
	second := ItemStack{ItemID: ItemDiamondPickaxe, Count: 1, Damage: 500}
	output, ok := GrindstoneResult(first, second)
	if !ok {
		t.Fatal("expected repair output")
	}
	wantDamage := 1561 - (561 + 1061 + 1561/20)
	if wantDamage < 0 {
		wantDamage = 0
	}
	if output.Damage != wantDamage {
		t.Fatalf("combined damage = %d, want %d", output.Damage, wantDamage)
	}
	if _, ok := GrindstoneResult(first, ItemStack{ItemID: ItemStone, Count: 1}); ok {
		t.Fatal("different item types must not combine")
	}
	if _, ok := GrindstoneResult(ItemStack{ItemID: ItemDiamondPickaxe, Count: 2}, ItemStack{}); ok {
		t.Fatal("stacked input must be rejected")
	}
}
