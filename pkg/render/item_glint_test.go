package render

import (
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestItemStackEnchantmentGlintOnlyAppearsForEnchantments(t *testing.T) {
	plain := inventory.ItemStack{ItemID: inventory.ItemIronSword, Count: 1}
	enchanted := plain
	enchanted.Components = nbt.NewCompound()
	component := nbt.NewCompound()
	levels := nbt.NewCompound()
	levels.Put("minecraft:sharpness", &nbt.IntTag{Value: 1})
	component.Put("levels", levels)
	enchanted.Components.Put("minecraft:enchantments", component)
	emptyEnchantments := plain
	emptyEnchantments.Components = nbt.NewCompound()
	emptyEnchantments.Components.Put("minecraft:enchantments", nbt.NewCompound())
	emptyStack := enchanted
	emptyStack.Count = 0

	rendered := func(stack inventory.ItemStack) []uint32 {
		fb := NewFramebuffer(24, 24)
		fb.Clear(0xFF101010)
		fb.DrawItemStackIconScaled(4, 4, stack, 1)
		return append([]uint32(nil), fb.Color...)
	}
	plainPixels := rendered(plain)
	if got := rendered(emptyEnchantments); !equalPixels(got, plainPixels) {
		t.Fatal("empty enchantment component added a glint")
	}
	if got := rendered(enchanted); equalPixels(got, plainPixels) {
		t.Fatal("nonempty enchantment component did not add a glint")
	}
	emptyPixels := NewFramebuffer(24, 24)
	emptyPixels.Clear(0xFF101010)
	emptyPixels.DrawItemStackIconScaled(4, 4, emptyStack, 1)
	blank := NewFramebuffer(24, 24)
	blank.Clear(0xFF101010)
	if !equalPixels(emptyPixels.Color, blank.Color) {
		t.Fatal("empty enchanted stack rendered an icon or glint")
	}
}

func TestEnchantedGoldenAppleAndBookHaveIntrinsicGlint(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemEnchantedGoldenApple, inventory.ItemEnchantedBook} {
		plain := NewFramebuffer(24, 24)
		plain.Clear(0xFF101010)
		plain.DrawItemSprite16x16(4, 4, itemID)
		glint := NewFramebuffer(24, 24)
		glint.Clear(0xFF101010)
		glint.DrawItemIconScaled(4, 4, itemID, 1)
		if equalPixels(plain.Color, glint.Color) {
			t.Errorf("item %d is missing its intrinsic enchantment glint", itemID)
		}
	}
}

func TestItemEnchantmentGlintHasTwoMovingLayers(t *testing.T) {
	sprite := GetItemSprite16x16(inventory.ItemIronSword)
	renderAt := func(milliseconds int64) []uint32 {
		fb := NewFramebuffer(24, 24)
		fb.Clear(0xFF101010)
		fb.DrawItemSprite16x16(4, 4, inventory.ItemIronSword)
		fb.drawItemEnchantmentGlintAt(4, 4, 1, sprite, time.UnixMilli(milliseconds))
		return append([]uint32(nil), fb.Color...)
	}
	first := renderAt(0)
	if got := renderAt(195); equalPixels(first, got) {
		t.Fatal("enchantment glint did not move between animation phases")
	}
}

func equalPixels(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}
