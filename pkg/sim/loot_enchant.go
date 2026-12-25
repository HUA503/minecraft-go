package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// vaultLootEnchantDefinition is the subset of Java 26.3 enchantment data that
// can be selected for the six equipment items in trial-vault loot tables.
// Costs and weights follow their vanilla enchantment definitions; item IDs
// model each definition's primary_items tag.
type vaultLootEnchantDefinition struct {
	name                         string
	maxLevel, weight             int
	minCostBase, minCostPerLevel int
	maxCostBase, maxCostPerLevel int
	itemIDs                      []int32
	exclusiveSet                 string
	treasure                     bool
}

var vaultLootEnchantDefinitions = []vaultLootEnchantDefinition{
	{name: "minecraft:power", maxLevel: 5, weight: 10, minCostBase: 1, minCostPerLevel: 10, maxCostBase: 16, maxCostPerLevel: 10, itemIDs: []int32{inventory.ItemBow}},
	{name: "minecraft:punch", maxLevel: 2, weight: 2, minCostBase: 12, minCostPerLevel: 20, maxCostBase: 37, maxCostPerLevel: 20, itemIDs: []int32{inventory.ItemBow}},
	{name: "minecraft:flame", maxLevel: 1, weight: 2, minCostBase: 20, maxCostBase: 50, itemIDs: []int32{inventory.ItemBow}},
	{name: "minecraft:infinity", maxLevel: 1, weight: 1, minCostBase: 20, maxCostBase: 50, itemIDs: []int32{inventory.ItemBow}, exclusiveSet: "infinity_mending"},

	{name: "minecraft:quick_charge", maxLevel: 3, weight: 5, minCostBase: 12, minCostPerLevel: 20, maxCostBase: 50, itemIDs: []int32{inventory.ItemCrossbow}},
	{name: "minecraft:piercing", maxLevel: 4, weight: 10, minCostBase: 1, minCostPerLevel: 10, maxCostBase: 50, itemIDs: []int32{inventory.ItemCrossbow}, exclusiveSet: "crossbow_shot"},
	{name: "minecraft:multishot", maxLevel: 1, weight: 2, minCostBase: 20, maxCostBase: 50, itemIDs: []int32{inventory.ItemCrossbow}, exclusiveSet: "crossbow_shot"},

	{name: "minecraft:protection", maxLevel: 4, weight: 10, minCostBase: 1, minCostPerLevel: 11, maxCostBase: 12, maxCostPerLevel: 11, itemIDs: []int32{inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}, exclusiveSet: "armor_protection"},
	{name: "minecraft:fire_protection", maxLevel: 4, weight: 5, minCostBase: 10, minCostPerLevel: 8, maxCostBase: 18, maxCostPerLevel: 8, itemIDs: []int32{inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}, exclusiveSet: "armor_protection"},
	{name: "minecraft:blast_protection", maxLevel: 4, weight: 2, minCostBase: 5, minCostPerLevel: 8, maxCostBase: 13, maxCostPerLevel: 8, itemIDs: []int32{inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}, exclusiveSet: "armor_protection"},
	{name: "minecraft:projectile_protection", maxLevel: 4, weight: 5, minCostBase: 3, minCostPerLevel: 6, maxCostBase: 9, maxCostPerLevel: 6, itemIDs: []int32{inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}, exclusiveSet: "armor_protection"},
	{name: "minecraft:thorns", maxLevel: 3, weight: 1, minCostBase: 10, minCostPerLevel: 20, maxCostBase: 60, maxCostPerLevel: 20, itemIDs: []int32{inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}},

	{name: "minecraft:sharpness", maxLevel: 5, weight: 10, minCostBase: 1, minCostPerLevel: 11, maxCostBase: 21, maxCostPerLevel: 11, itemIDs: []int32{inventory.ItemIronAxe, inventory.ItemDiamondAxe}, exclusiveSet: "damage"},
	{name: "minecraft:smite", maxLevel: 5, weight: 5, minCostBase: 5, minCostPerLevel: 8, maxCostBase: 25, maxCostPerLevel: 8, itemIDs: []int32{inventory.ItemIronAxe, inventory.ItemDiamondAxe}, exclusiveSet: "damage"},
	{name: "minecraft:bane_of_arthropods", maxLevel: 5, weight: 5, minCostBase: 5, minCostPerLevel: 8, maxCostBase: 25, maxCostPerLevel: 8, itemIDs: []int32{inventory.ItemIronAxe, inventory.ItemDiamondAxe}, exclusiveSet: "damage"},
	{name: "minecraft:efficiency", maxLevel: 5, weight: 10, minCostBase: 1, minCostPerLevel: 10, maxCostBase: 51, maxCostPerLevel: 10, itemIDs: []int32{inventory.ItemIronAxe, inventory.ItemDiamondAxe}},
	{name: "minecraft:silk_touch", maxLevel: 1, weight: 1, minCostBase: 15, maxCostBase: 65, itemIDs: []int32{inventory.ItemIronAxe, inventory.ItemDiamondAxe}, exclusiveSet: "fortune_silk"},
	{name: "minecraft:fortune", maxLevel: 3, weight: 2, minCostBase: 15, minCostPerLevel: 9, maxCostBase: 65, maxCostPerLevel: 9, itemIDs: []int32{inventory.ItemIronAxe, inventory.ItemDiamondAxe}, exclusiveSet: "fortune_silk"},

	{name: "minecraft:unbreaking", maxLevel: 3, weight: 5, minCostBase: 5, minCostPerLevel: 8, maxCostBase: 55, maxCostPerLevel: 8, itemIDs: []int32{inventory.ItemBow, inventory.ItemCrossbow, inventory.ItemIronAxe, inventory.ItemDiamondAxe, inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}},
	{name: "minecraft:mending", maxLevel: 1, weight: 2, minCostBase: 25, maxCostBase: 75, itemIDs: []int32{inventory.ItemBow, inventory.ItemCrossbow, inventory.ItemIronAxe, inventory.ItemDiamondAxe, inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}, exclusiveSet: "infinity_mending", treasure: true},
	{name: "minecraft:binding_curse", maxLevel: 1, weight: 1, minCostBase: 25, maxCostBase: 50, itemIDs: []int32{inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}, treasure: true},
	{name: "minecraft:vanishing_curse", maxLevel: 1, weight: 1, minCostBase: 25, maxCostBase: 50, itemIDs: []int32{inventory.ItemBow, inventory.ItemCrossbow, inventory.ItemIronAxe, inventory.ItemDiamondAxe, inventory.ItemIronChestplate, inventory.ItemDiamondChestplate}, treasure: true},
}

func vaultItemEnchantability(itemID int32) int {
	switch itemID {
	case inventory.ItemBow, inventory.ItemCrossbow:
		return 1
	case inventory.ItemIronAxe:
		return 14
	case inventory.ItemDiamondAxe, inventory.ItemDiamondChestplate:
		return 10
	case inventory.ItemIronChestplate:
		return 9
	default:
		return 0
	}
}

func vaultEnchantmentCost(base, perLevel, level int) int {
	return base + perLevel*(level-1)
}

func vaultHasItemID(ids []int32, itemID int32) bool {
	for _, id := range ids {
		if id == itemID {
			return true
		}
	}
	return false
}

func vaultPossibleEnchantments(itemID int32, power int) []vaultLootEnchantDefinition {
	if vaultItemEnchantability(itemID) <= 0 {
		return nil
	}
	possible := make([]vaultLootEnchantDefinition, 0, 12)
	for _, def := range vaultLootEnchantDefinitions {
		if !vaultHasItemID(def.itemIDs, itemID) {
			continue
		}
		for level := def.maxLevel; level >= 1; level-- {
			if power >= vaultEnchantmentCost(def.minCostBase, def.minCostPerLevel, level) && power <= vaultEnchantmentCost(def.maxCostBase, def.maxCostPerLevel, level) {
				copy := def
				copy.maxLevel = level
				possible = append(possible, copy)
				break
			}
		}
	}
	return possible
}

// generateLootEnchantments implements the enchanting-table roll used by the
// vault's enchant_with_levels functions. The returned map is ready to put in
// the `levels` compound of minecraft:enchantments.
func generateLootEnchantments(itemID int32, level int, nextRandom func() uint64) map[string]int32 {
	enchantability := vaultItemEnchantability(itemID)
	if enchantability <= 0 || nextRandom == nil || level < 0 {
		return nil
	}
	bonusBound := uint64(enchantability/4 + 1)
	level += 1 + int(nextRandom()%bonusBound) + int(nextRandom()%bonusBound)
	perturbation := (vaultRandomFloat(nextRandom) + vaultRandomFloat(nextRandom) - 1) * 0.15
	level = int(math.Round(float64(level) * float64(1+perturbation)))
	if level < 1 {
		level = 1
	}
	possible := vaultPossibleEnchantments(itemID, level)
	if len(possible) == 0 {
		return nil
	}
	chosen := make(map[string]int32, 4)
	for {
		picked, ok := vaultWeightedEnchantment(possible, nextRandom)
		if !ok {
			break
		}
		chosen[picked.name] = int32(picked.maxLevel)
		if nextRandom()%50 > uint64(level) {
			break
		}
		level /= 2
		filtered := possible[:0]
		for _, candidate := range possible {
			if !vaultEnchantmentsCompatible(picked, candidate) {
				continue
			}
			filtered = append(filtered, candidate)
		}
		possible = filtered
		if len(possible) == 0 {
			break
		}
	}
	return chosen
}

func vaultRandomFloat(nextRandom func() uint64) float32 {
	return float32(nextRandom()>>40) / float32(1<<24)
}

func vaultWeightedEnchantment(possible []vaultLootEnchantDefinition, nextRandom func() uint64) (vaultLootEnchantDefinition, bool) {
	total := 0
	for _, def := range possible {
		total += def.weight
	}
	if total <= 0 {
		return vaultLootEnchantDefinition{}, false
	}
	roll := int(nextRandom() % uint64(total))
	for _, def := range possible {
		if roll < def.weight {
			return def, true
		}
		roll -= def.weight
	}
	return vaultLootEnchantDefinition{}, false
}

func vaultEnchantmentsCompatible(first, second vaultLootEnchantDefinition) bool {
	return first.name != second.name && (first.exclusiveSet == "" || first.exclusiveSet != second.exclusiveSet)
}
