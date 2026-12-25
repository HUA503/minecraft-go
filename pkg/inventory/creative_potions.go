package inventory

import "strings"

// The Java Food & Drinks creative tab expands the potion item family into
// named potion-content stacks. These local IDs exist only in the picker; the
// stack placed into an inventory always uses one of the three real bottle IDs.
const creativePotionVariantBase int32 = 1_000_000

type creativePotionVariant struct {
	itemID int32
	potion string
	name   string
}

var creativePotionBaseTypes = [...]creativePotionVariant{
	{potion: "minecraft:awkward", name: "尴尬药水"},
	{potion: "minecraft:mundane", name: "平凡药水"},
	{potion: "minecraft:thick", name: "浓稠药水"},
	{potion: "minecraft:fire_resistance", name: "抗火药水"},
	{potion: "minecraft:freezing", name: "冰冻药水"},
	{potion: "minecraft:harming", name: "伤害药水"},
	{potion: "minecraft:healing", name: "治疗药水"},
	{potion: "minecraft:infested", name: "虫蚀药水"},
	{potion: "minecraft:invisibility", name: "隐身药水"},
	{potion: "minecraft:leaping", name: "跳跃药水"},
	{potion: "minecraft:luck", name: "幸运药水"},
	{potion: "minecraft:night_vision", name: "夜视药水"},
	{potion: "minecraft:oozing", name: "渗浆药水"},
	{potion: "minecraft:poison", name: "剧毒药水"},
	{potion: "minecraft:regeneration", name: "再生药水"},
	{potion: "minecraft:slow_falling", name: "缓降药水"},
	{potion: "minecraft:slowness", name: "迟缓药水"},
	{potion: "minecraft:strength", name: "力量药水"},
	{potion: "minecraft:swiftness", name: "迅捷药水"},
	{potion: "minecraft:turtle_master", name: "神龟药水"},
	{potion: "minecraft:water_breathing", name: "水肺药水"},
	{potion: "minecraft:weakness", name: "虚弱药水"},
	{potion: "minecraft:weaving", name: "盘丝药水"},
	{potion: "minecraft:wind_charged", name: "蓄风药水"},
}

var creativePotionLongTypes = [...]string{
	"minecraft:fire_resistance", "minecraft:invisibility", "minecraft:leaping", "minecraft:night_vision",
	"minecraft:poison", "minecraft:regeneration", "minecraft:slow_falling", "minecraft:slowness",
	"minecraft:strength", "minecraft:swiftness", "minecraft:turtle_master", "minecraft:water_breathing", "minecraft:weakness", "minecraft:freezing",
}

var creativePotionStrongTypes = [...]string{
	"minecraft:harming", "minecraft:healing", "minecraft:leaping", "minecraft:poison", "minecraft:regeneration",
	"minecraft:slowness", "minecraft:strength", "minecraft:swiftness", "minecraft:turtle_master",
}

var creativePotionVariants = buildCreativePotionVariants()

func buildCreativePotionVariants() []creativePotionVariant {
	variants := make([]creativePotionVariant, 0, 3*(len(creativePotionBaseTypes)+len(creativePotionLongTypes)+len(creativePotionStrongTypes)))
	for _, itemID := range [...]int32{ItemWaterPotion, ItemSplashPotion, ItemLingeringPotion} {
		prefix := ""
		if itemID == ItemSplashPotion {
			prefix = "喷溅型"
		} else if itemID == ItemLingeringPotion {
			prefix = "滞留型"
		}
		appendType := func(potion, name string) {
			label := name
			if prefix != "" {
				label = prefix + name
			}
			variants = append(variants, creativePotionVariant{itemID: itemID, potion: potion, name: label})
		}
		for _, base := range creativePotionBaseTypes {
			appendType(base.potion, base.name)
		}
		for _, potion := range creativePotionLongTypes {
			base := strings.TrimPrefix(potion, "minecraft:")
			name := creativePotionBaseName(base) + "（延长）"
			appendType("minecraft:long_"+base, name)
		}
		for _, potion := range creativePotionStrongTypes {
			base := strings.TrimPrefix(potion, "minecraft:")
			name := creativePotionBaseName(base) + "（强化）"
			appendType("minecraft:strong_"+base, name)
		}
	}
	return variants
}

func creativePotionBaseName(name string) string {
	for _, variant := range creativePotionBaseTypes {
		if strings.TrimPrefix(variant.potion, "minecraft:") == name {
			return variant.name
		}
	}
	return name + "药水"
}

func creativePotionVariantByID(itemID int32) (creativePotionVariant, bool) {
	index := itemID - creativePotionVariantBase
	if index < 0 || index >= int32(len(creativePotionVariants)) {
		return creativePotionVariant{}, false
	}
	return creativePotionVariants[index], true
}

// CreativePotionVariant resolves a picker-only potion key to its named potion
// contents type. The key must never be stored as an ItemStack.ItemID.
func CreativePotionVariant(itemID int32) (string, bool) {
	variant, ok := creativePotionVariantByID(itemID)
	return variant.potion, ok
}

// CreativePotionItemID resolves a picker-only potion key to its bottle item.
func CreativePotionItemID(itemID int32) (int32, bool) {
	variant, ok := creativePotionVariantByID(itemID)
	return variant.itemID, ok
}

func creativePotionVariantID(index int) int32 {
	return creativePotionVariantBase + int32(index)
}

func creativePotionItems() []CreativeItem {
	items := make([]CreativeItem, 0, len(creativePotionVariants))
	for index, variant := range creativePotionVariants {
		items = append(items, CreativeItem{
			ID: creativePotionVariantID(index), Name: variant.name, Category: CreativeFood,
		})
	}
	return items
}
