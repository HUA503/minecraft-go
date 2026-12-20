package inventory

import (
	"strings"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

const (
	ItemCauldron            int32 = 17803
	CauldronOuterTextureID  int32 = 69100
	CauldronInnerTextureID  int32 = 69101
	CauldronBottomTextureID int32 = 69102
	CauldronWaterTextureID  int32 = 69103
	CauldronLavaTextureID   int32 = 69104
	CauldronSnowTextureID   int32 = 69105
	CauldronStateBase       int32 = 68200
)

const (
	CauldronWater = iota
	CauldronPowderSnow
	CauldronLava
)

func CauldronBlockState(kind, level int) int32 {
	if kind < CauldronWater || kind > CauldronLava || (kind == CauldronLava && level != 0) || (kind != CauldronLava && (level < 1 || level > 3)) {
		return 0
	}
	return CauldronStateBase + int32(kind*4+level)
}

func CauldronStateProperties(state int32) (kind, level int, ok bool) {
	offset := state - CauldronStateBase
	if offset < 1 || offset > 11 {
		return 0, 0, false
	}
	kind, level = int(offset/4), int(offset%4)
	if kind == CauldronLava {
		return kind, level, level == 0
	}
	return kind, level, level >= 1 && level <= 3
}

// CauldronModelBoxes describes the empty cauldron's base and four thin walls.
func CauldronModelBoxes() []BlockBox {
	return []BlockBox{
		{MinX: 2.0 / 16, MinY: 0, MinZ: 2.0 / 16, MaxX: 14.0 / 16, MaxY: 3.0 / 16, MaxZ: 14.0 / 16},
		{MinX: 2.0 / 16, MinY: 3.0 / 16, MinZ: 2.0 / 16, MaxX: 14.0 / 16, MaxY: 16.0 / 16, MaxZ: 3.0 / 16},
		{MinX: 2.0 / 16, MinY: 3.0 / 16, MinZ: 13.0 / 16, MaxX: 14.0 / 16, MaxY: 16.0 / 16, MaxZ: 14.0 / 16},
		{MinX: 2.0 / 16, MinY: 3.0 / 16, MinZ: 3.0 / 16, MaxX: 3.0 / 16, MaxY: 16.0 / 16, MaxZ: 13.0 / 16},
		{MinX: 13.0 / 16, MinY: 3.0 / 16, MinZ: 3.0 / 16, MaxX: 14.0 / 16, MaxY: 16.0 / 16, MaxZ: 13.0 / 16},
	}
}

// WaterPotionStack carries the vanilla potion_contents component used by a water bottle.
func WaterPotionStack() ItemStack {
	return PotionStack(ItemWaterPotion, "minecraft:water")
}

// PotionStack creates a one-shot potion item with the vanilla named potion
// contents component. Empty or unqualified potion names are rejected.
func PotionStack(itemID int32, potion string) ItemStack {
	if !IsPotionItem(itemID) || !strings.HasPrefix(potion, "minecraft:") || len(potion) == len("minecraft:") {
		return ItemStack{}
	}
	components := nbt.NewCompound()
	contents := nbt.NewCompound()
	contents.Put("potion", &nbt.StringTag{Value: potion})
	components.Put("minecraft:potion_contents", contents)
	return ItemStack{ItemID: itemID, Count: 1, Components: components}
}

// IsPotionItem reports the three vanilla bottle forms that use potion_contents.
func IsPotionItem(itemID int32) bool {
	return itemID == ItemWaterPotion || itemID == ItemSplashPotion || itemID == ItemLingeringPotion
}

func IsWaterPotion(stack ItemStack) bool {
	return PotionType(stack) == "minecraft:water"
}

// PotionType reads the namespaced potion type from the vanilla potion_contents
// component. Empty string means the stack has no valid named potion payload.
func PotionType(stack ItemStack) string {
	if stack.Components == nil {
		return ""
	}
	contents, ok := stack.Components.Get("minecraft:potion_contents").(*nbt.CompoundTag)
	if !ok {
		return ""
	}
	potion, ok := contents.Get("potion").(*nbt.StringTag)
	if !ok || potion.Value == "" {
		return ""
	}
	return potion.Value
}
