package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCreativeCatalogSpriteCoverageAudit(t *testing.T) {
	missing := make([]string, 0)
	stickFallback := GetItemSprite16x16(inventory.ItemStick)
	for _, item := range inventory.CreativeCatalogView(inventory.CreativeAll) {
		sprite := GetItemSprite16x16(item.ID)
		if sprite == ([16][16]uint32{}) {
			name, _ := inventory.ItemRegistryName(item.ID)
			missing = append(missing, name+" (blank)")
			continue
		}
		if inventory.IsPlaceableBlock(item.ID) || item.ID == inventory.ItemStick {
			continue
		}
		if _, ok := GetOfficialItemSprite(item.ID); ok || sprite != stickFallback {
			continue
		}
		name, _ := inventory.ItemRegistryName(item.ID)
		missing = append(missing, name+" (generic stick fallback)")
	}
	if len(missing) > 0 {
		t.Fatalf("creative items missing visible item icons: %v", missing)
	}
}

func TestCreativePotionVariantsUseTheirBottleShapesAndTint(t *testing.T) {
	findPotion := func(bottleID int32, potion string) (int32, inventory.ItemStack) {
		for _, item := range inventory.CreativeCatalogView(inventory.CreativeFood) {
			if gotPotion, ok := inventory.CreativePotionVariant(item.ID); ok && gotPotion == potion {
				if gotBottle, ok := inventory.CreativePotionItemID(item.ID); ok && gotBottle == bottleID {
					return item.ID, inventory.CreativeStackFromItem(item, 2)
				}
			}
		}
		return 0, inventory.ItemStack{}
	}
	normalID, normal := findPotion(inventory.ItemWaterPotion, "minecraft:awkward")
	longID, longFire := findPotion(inventory.ItemWaterPotion, "minecraft:long_fire_resistance")
	splashID, splash := findPotion(inventory.ItemSplashPotion, "minecraft:awkward")
	lingeringID, lingering := findPotion(inventory.ItemLingeringPotion, "minecraft:awkward")
	for label, stack := range map[string]inventory.ItemStack{
		"normal": normal, "long": longFire, "splash": splash, "lingering": lingering,
	} {
		if stack.IsEmpty() || stack.Count != 1 {
			t.Fatalf("%s creative potion stack=%+v", label, stack)
		}
	}
	if normal.ItemID != inventory.ItemWaterPotion || inventory.PotionType(normal) != "minecraft:awkward" {
		t.Fatalf("normal potion stack=%+v potion=%q", normal, inventory.PotionType(normal))
	}
	if longFire.ItemID != inventory.ItemWaterPotion || inventory.PotionType(longFire) != "minecraft:long_fire_resistance" {
		t.Fatalf("long potion stack=%+v potion=%q", longFire, inventory.PotionType(longFire))
	}
	if splash.ItemID != inventory.ItemSplashPotion || inventory.PotionType(splash) != "minecraft:awkward" {
		t.Fatalf("splash potion stack=%+v potion=%q", splash, inventory.PotionType(splash))
	}
	if lingering.ItemID != inventory.ItemLingeringPotion || inventory.PotionType(lingering) != "minecraft:awkward" {
		t.Fatalf("lingering potion stack=%+v potion=%q", lingering, inventory.PotionType(lingering))
	}

	baseFireID, _ := findPotion(inventory.ItemWaterPotion, "minecraft:fire_resistance")
	if got, want := GetItemSprite16x16(baseFireID), GetItemSprite16x16(longID); got != want {
		t.Fatal("long potion did not reuse the matching base potion tint")
	}
	if got := GetItemSprite16x16(normalID); got == GetItemSprite16x16(splashID) {
		t.Fatal("splash potion icon used the regular potion bottle shape")
	}
	if got := GetItemSprite16x16(normalID); got == GetItemSprite16x16(lingeringID) {
		t.Fatal("lingering potion icon used the regular potion bottle shape")
	}
}
