package inventory

// The Java Food & Drinks creative tab expands the potion item family into
// named potion-content stacks. These local IDs exist only in the picker; the
// stack placed into an inventory always uses one of the three real bottle IDs.
const creativePotionVariantBase int32 = 1_000_000

type creativePotionVariant struct {
	potion string
	name   string
}

var creativePotionVariants = [...]creativePotionVariant{
	{"minecraft:awkward", "尴尬药水"},
	{"minecraft:mundane", "平凡药水"},
	{"minecraft:thick", "浓稠药水"},
	{"minecraft:fire_resistance", "抗火药水"},
	{"minecraft:freezing", "冰冻药水"},
	{"minecraft:harming", "伤害药水"},
	{"minecraft:healing", "治疗药水"},
	{"minecraft:infested", "虫蚀药水"},
	{"minecraft:invisibility", "隐身药水"},
	{"minecraft:leaping", "跳跃药水"},
	{"minecraft:luck", "幸运药水"},
	{"minecraft:night_vision", "夜视药水"},
	{"minecraft:oozing", "渗浆药水"},
	{"minecraft:poison", "剧毒药水"},
	{"minecraft:regeneration", "再生药水"},
	{"minecraft:slow_falling", "缓降药水"},
	{"minecraft:slowness", "迟缓药水"},
	{"minecraft:strength", "力量药水"},
	{"minecraft:swiftness", "迅捷药水"},
	{"minecraft:turtle_master", "神龟药水"},
	{"minecraft:water_breathing", "水肺药水"},
	{"minecraft:weakness", "虚弱药水"},
	{"minecraft:weaving", "盘丝药水"},
	{"minecraft:wind_charged", "蓄风药水"},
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
