package sim

import (
	"reflect"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestVaultPossibleEnchantmentsUsePrimaryItemsAndCostRanges(t *testing.T) {
	bowAtOne := vaultPossibleEnchantments(inventory.ItemBow, 1)
	if len(bowAtOne) != 1 || bowAtOne[0].name != "minecraft:power" || bowAtOne[0].maxLevel != 1 {
		t.Fatalf("bow candidates at power 1 = %+v; want Power I only", bowAtOne)
	}
	bowAtEleven := vaultPossibleEnchantments(inventory.ItemBow, 11)
	var powerLevel int
	for _, candidate := range bowAtEleven {
		if candidate.name == "minecraft:power" {
			powerLevel = candidate.maxLevel
		}
	}
	if powerLevel != 2 {
		t.Fatalf("Power at cost boundary 11 = %d; want level II", powerLevel)
	}
	for _, candidate := range vaultPossibleEnchantments(inventory.ItemBow, 100) {
		if candidate.name == "minecraft:sharpness" {
			t.Fatal("sharpness is not a primary enchantment for bows")
		}
	}
	quickChargeLevel := func(power int) int {
		for _, candidate := range vaultPossibleEnchantments(inventory.ItemCrossbow, power) {
			if candidate.name == "minecraft:quick_charge" {
				return candidate.maxLevel
			}
		}
		return 0
	}
	if got := quickChargeLevel(40); got != 2 {
		t.Fatalf("Quick Charge at cost 40 = %d; want II", got)
	}
	if got := quickChargeLevel(52); got != 0 {
		t.Fatalf("Quick Charge at cost 52 = %d; level III exceeds the fixed max cost", got)
	}
	if candidates := vaultPossibleEnchantments(inventory.ItemAir, 100); len(candidates) != 0 {
		t.Fatalf("air candidates = %+v; want none", candidates)
	}
}

func TestVaultLootEnchantGenerationStaysCompatibleAndValid(t *testing.T) {
	itemIDs := []int32{inventory.ItemBow, inventory.ItemCrossbow, inventory.ItemIronAxe, inventory.ItemIronChestplate, inventory.ItemDiamondAxe, inventory.ItemDiamondChestplate}
	for _, itemID := range itemIDs {
		for seed := uint64(1); seed <= 250; seed++ {
			state := seed
			next := func() uint64 {
				state ^= state << 13
				state ^= state >> 7
				state ^= state << 17
				return state
			}
			enchantments := generateLootEnchantments(itemID, 20, next)
			if len(enchantments) == 0 {
				continue // enchant_with_levels can legitimately produce a plain item.
			}
			levels := nbt.NewCompound()
			for name, level := range enchantments {
				levels.Put(name, &nbt.IntTag{Value: level})
			}
			component := nbt.NewCompound()
			component.Put("levels", levels)
			if !validVaultGearEnchantments(itemID, component) {
				t.Fatalf("item %d generated invalid/incompatible enchantments: %v", itemID, enchantments)
			}
		}
	}
}

func TestVaultEjectionQueuePreservesGeneratedGearEnchantments(t *testing.T) {
	levels := nbt.NewCompound()
	levels.Put("minecraft:power", &nbt.IntTag{Value: 3})
	levels.Put("minecraft:flame", &nbt.IntTag{Value: 1})
	value := nbt.NewCompound()
	value.Put("levels", levels)
	components := nbt.NewCompound()
	components.Put("minecraft:enchantments", value)
	want := inventory.ItemStack{ItemID: inventory.ItemBow, Count: 1, Components: components}
	entity := newVaultBlockEntity(world.BlockPos{X: 3, Y: 70, Z: -7})
	if err := setVaultEjectQueue(entity, []inventory.ItemStack{want}); err != nil {
		t.Fatal(err)
	}
	got, err := vaultEjectQueue(entity)
	if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0], want) {
		t.Fatalf("generated gear round trip = %+v err=%v; want %+v", got, err, want)
	}
}
