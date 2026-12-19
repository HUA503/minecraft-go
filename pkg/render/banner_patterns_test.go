package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestBannerItemSpriteAppliesOrderedPatternComponents(t *testing.T) {
	stack := inventory.ItemStack{ItemID: inventory.FirstColoredBannerItem, Count: 1, Components: nbt.NewCompound()}
	patterns := []nbt.Tag{}
	for _, entry := range [][2]string{{"stripe_bottom", "red"}, {"stripe_top", "blue"}} {
		pattern := nbt.NewCompound()
		pattern.Put("pattern", &nbt.StringTag{Value: "minecraft:" + entry[0]})
		pattern.Put("color", &nbt.StringTag{Value: entry[1]})
		patterns = append(patterns, pattern)
	}
	stack.Components.Put("minecraft:banner_patterns", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: patterns})

	sprite := GetItemStackSprite16x16(stack)
	if sprite[1][6] != bannerDyeColors["blue"] {
		t.Fatalf("top pattern pixel=%08x, want blue %08x", sprite[1][6], bannerDyeColors["blue"])
	}
	if sprite[10][6] != bannerDyeColors["red"] {
		t.Fatalf("bottom pattern pixel=%08x, want red %08x", sprite[10][6], bannerDyeColors["red"])
	}
	if sprite[5][6] == bannerDyeColors["blue"] || sprite[5][6] == bannerDyeColors["red"] {
		t.Fatalf("middle banner pixel unexpectedly painted: %08x", sprite[5][6])
	}
}

func TestBannerItemSpriteIgnoresMalformedPatternList(t *testing.T) {
	stack := inventory.ItemStack{ItemID: inventory.FirstColoredBannerItem, Count: 1, Components: nbt.NewCompound()}
	stack.Components.Put("minecraft:banner_patterns", &nbt.StringTag{Value: "invalid"})
	if got, want := GetItemStackSprite16x16(stack), GetItemSprite16x16(stack.ItemID); got != want {
		t.Fatal("malformed pattern component changed the banner icon")
	}
}

func TestEveryLoomPatternHasVisiblePixelsInBannerIcon(t *testing.T) {
	patterns := inventory.LoomPatternOptions(inventory.ItemAir)
	patterns = append(patterns, "field_masoned", "bordure_indented", "flower", "creeper", "skull", "mojang", "globe", "piglin", "flow", "guster")
	for _, pattern := range patterns {
		visible := false
		for y := 0; y < 10 && !visible; y++ {
			for x := 0; x < 8; x++ {
				if bannerPatternPixel(pattern, (float64(x)+.5)/8, (float64(y)+.5)/10) {
					visible = true
					break
				}
			}
		}
		if !visible {
			t.Errorf("pattern %q has no pixels at banner icon resolution", pattern)
		}
	}
}
