package render

import (
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestRenderIsometricBlock16x16(t *testing.T) {
	blocks := []int32{
		inventory.ItemGrass,
		inventory.ItemStone,
		inventory.ItemCobblestone,
		inventory.ItemDirt,
		inventory.ItemOakPlanks,
		inventory.ItemOakLog,
		inventory.ItemCraftingTable,
		inventory.ItemFurnace,
		56, // Diamond Ore
	}

	for _, b := range blocks {
		sprite := RenderIsometricBlock16x16(b)
		nonZeroCount := 0
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				if sprite[y][x] != 0 {
					nonZeroCount++
				}
			}
		}
		// A 16x16 isometric voxel cube occupies ~120 to 180 pixels inside the 256 pixel grid
		if nonZeroCount < 100 || nonZeroCount > 230 {
			t.Fatalf("block %d produced abnormal pixel count %d in 16x16 isometric cube", b, nonZeroCount)
		}
	}
}

func TestShulkerBoxItemsUseTheirOfficialColorTextures(t *testing.T) {
	ids := []int32{inventory.ItemShulkerBox}
	for id := inventory.FirstDyedShulkerBox; id <= inventory.LastDyedShulkerBox; id++ {
		ids = append(ids, id)
	}
	for _, id := range ids {
		definition, ok := inventory.ExtendedBlockByID(id)
		if !ok {
			t.Fatalf("missing shulker definition for runtime ID %d", id)
		}
		if _, ok := GetOfficialTexture("block", definition.TextureItem); !ok {
			t.Errorf("shulker %s has no official item model texture %q", definition.Name, definition.TextureItem)
		}
		if _, ok := GetOfficialItemSprite(id); !ok {
			t.Errorf("shulker %s has no rendered item icon", definition.Name)
		}
	}
}

func TestOfficialItemImageIsCachedRGBAViewOfSprite(t *testing.T) {
	first, ok := GetOfficialItemImage(inventory.ItemDiamond)
	if !ok || first == nil {
		t.Fatal("diamond sprite image is unavailable")
	}
	second, ok := GetOfficialItemImage(inventory.ItemDiamond)
	if !ok || second != first {
		t.Fatal("item sprite image was not reused from cache")
	}
	sprite, ok := GetOfficialItemSprite(inventory.ItemDiamond)
	if !ok {
		t.Fatal("diamond sprite is unavailable")
	}
	for y := range sprite {
		for x, expected := range sprite[y] {
			if got := first.Pixels[y*16+x]; got != expected {
				t.Fatalf("sprite pixel (%d,%d) = %#08x, want %#08x", x, y, got, expected)
			}
		}
	}
}

func TestWaterPotionSpriteTintsVanillaOverlayBlue(t *testing.T) {
	sprite, ok := GetOfficialItemSprite(inventory.ItemWaterPotion)
	if !ok {
		t.Fatal("water potion sprite unavailable")
	}
	mask, ok := GetOfficialTexture("item", "potion_overlay")
	if !ok {
		t.Fatal("vanilla potion overlay unavailable")
	}
	checked := false
	for y := range mask {
		for x, pixel := range mask[y] {
			if pixel>>24 == 0 {
				continue
			}
			result := sprite[y][x]
			if result&0xff <= (result>>16)&0xff {
				t.Fatalf("water potion pixel is not blue at %d,%d: %#08x", x, y, result)
			}
			checked = true
			break
		}
		if checked {
			break
		}
	}
	if !checked {
		t.Fatal("potion overlay mask has no visible pixels")
	}
}

func TestWaterPotionBottleFormsHaveDistinctOfficialSprites(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemWaterPotion, inventory.ItemSplashPotion, inventory.ItemLingeringPotion} {
		sprite, ok := GetOfficialItemSprite(itemID)
		if !ok || sprite == ([16][16]uint32{}) {
			t.Errorf("water potion bottle form %d has no sprite", itemID)
		}
	}
	regular, _ := GetOfficialItemSprite(inventory.ItemWaterPotion)
	splash, _ := GetOfficialItemSprite(inventory.ItemSplashPotion)
	lingering, _ := GetOfficialItemSprite(inventory.ItemLingeringPotion)
	if regular == splash || regular == lingering || splash == lingering {
		t.Fatal("potion bottle forms did not use distinct base textures")
	}
}

func TestPotionStackSpriteUsesPotionContentsTint(t *testing.T) {
	water := inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:water")
	healing := inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:healing")
	poison := inventory.PotionStack(inventory.ItemSplashPotion, "minecraft:poison")
	waterSprite := GetItemStackSprite16x16(water)
	healingSprite := GetItemStackSprite16x16(healing)
	poisonSprite := GetItemStackSprite16x16(poison)
	if waterSprite == healingSprite || healingSprite == poisonSprite || waterSprite == poisonSprite {
		t.Fatal("potion contents or bottle form did not affect the item icon")
	}
	if got := GetItemStackSprite16x16(inventory.PotionStack(inventory.ItemLingeringPotion, "minecraft:healing")); got == healingSprite {
		t.Fatal("lingering and drinkable healing potion icons are identical")
	}
}

func TestJava263ColoredStairItemIconsUseTheirShape(t *testing.T) {
	for _, stair := range inventory.ModernStairItemDefinitions() {
		source, ok := inventory.ExtendedBlockByName(strings.TrimSuffix(stair.Name, "_stairs"))
		if !ok {
			if stair.Name == "minecraft:white_wool_stairs" {
				source = inventory.ExtendedBlockDefinition{RuntimeID: 35} // legacy white-wool runtime ID
				ok = true
			}
			if !ok {
				t.Fatalf("stair %s source block is not registered", stair.Name)
			}
		}
		stairIcon := RenderIsometricBlock16x16(stair.RuntimeID)
		blockIcon := RenderIsometricBlock16x16(source.RuntimeID)
		visible := 0
		different := false
		for y := range stairIcon {
			for x := range stairIcon[y] {
				if stairIcon[y][x] != 0 {
					visible++
				}
				if stairIcon[y][x] != blockIcon[y][x] {
					different = true
				}
			}
		}
		if visible == 0 || !different {
			t.Errorf("stair %s icon has %d visible pixels and differs from its source block=%t", stair.Name, visible, different)
		}
	}
}

func TestWoodStairItemIconsUseTheirShapeAndTextures(t *testing.T) {
	for _, stair := range inventory.ModernWoodStairItemDefinitions() {
		t.Run(stair.Name, func(t *testing.T) {
			if Textures[stair.RuntimeID] == nil {
				t.Fatal("wood stair world texture is missing")
			}
			icon := RenderIsometricBlock16x16(stair.RuntimeID)
			visible := 0
			for _, row := range icon {
				for _, pixel := range row {
					if pixel>>24 != 0 {
						visible++
					}
				}
			}
			if visible < 40 {
				t.Fatalf("wood stair icon has only %d visible pixels", visible)
			}
		})
	}
}

func TestJava263ColoredCushionItemsUseOfficialSprites(t *testing.T) {
	for id := inventory.FirstCushionBlock; id <= inventory.LastCushionBlock; id++ {
		if name := GetOfficialItemTextureName(id); name == "" {
			t.Fatalf("cushion %d has no item texture mapping", id)
		}
		if _, ok := GetOfficialItemSprite(id); !ok {
			t.Errorf("official cushion sprite for item %d is missing", id)
		}
		if texture := Textures[id]; texture == nil {
			t.Errorf("cushion %d has no world texture", id)
		}
	}
}

func TestColoredCushionWorldTexturesAreEmbedded(t *testing.T) {
	for id := inventory.FirstCushionBlock; id <= inventory.LastCushionBlock; id++ {
		block, ok := inventory.ExtendedBlockByID(id)
		if !ok {
			t.Fatalf("cushion block %d is not registered", id)
		}
		path := "assets/textures/entity/cushion/" + block.TextureTop + ".png"
		if _, err := EmbeddedTextures.ReadFile(path); err != nil {
			t.Errorf("embedded world texture for %s is missing at %s: %v", block.Name, path, err)
		}
	}
}

func TestSlabItemIconsUsePartialBlockSilhouettes(t *testing.T) {
	full := RenderIsometricBlock16x16(inventory.ItemStone)
	bottom := RenderIsometricBlock16x16(inventory.ItemStoneSlab)
	top := RenderIsometricBlock16x16(inventory.BlockStoneSlabTop)
	if bottom == full || top == full || bottom == top {
		t.Fatal("top, bottom, and full stone block icons must have distinct silhouettes")
	}
	firstPixel := func(sprite [16][16]uint32) int {
		for y := range sprite {
			for x := range sprite[y] {
				if sprite[y][x]>>24 != 0 {
					return y
				}
			}
		}
		return 16
	}
	if got, want := firstPixel(bottom), firstPixel(full)+4; got != want {
		t.Errorf("bottom slab silhouette starts at y=%d, want %d (full block shifted by half-height)", got, want)
	}
	if got, want := firstPixel(top), firstPixel(full); got != want {
		t.Errorf("top slab silhouette starts at y=%d, want %d", got, want)
	}
}

func TestModernCreativeMaterialItemsUseOfficialIcons(t *testing.T) {
	for _, item := range inventory.ModernCreativeItemDefinitions() {
		t.Run(item.Name, func(t *testing.T) {
			if got := GetOfficialItemTextureName(item.RuntimeID); got != item.Texture {
				t.Fatalf("official texture = %q, want %q", got, item.Texture)
			}
			if _, ok := GetOfficialItemSprite(item.RuntimeID); !ok {
				t.Fatalf("official sprite %q is missing", item.Texture)
			}
			sprite := GetItemSprite16x16(item.RuntimeID)
			nonTransparent := 0
			for y := range sprite {
				for x := range sprite[y] {
					if sprite[y][x]>>24 != 0 {
						nonTransparent++
					}
				}
			}
			if nonTransparent == 0 {
				t.Fatal("generated item icon is empty")
			}
		})
	}
}

func TestIceBallHasDistinctIcyCreativeIcon(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemIceBall); got != "ice_ball" {
		t.Fatalf("ice ball texture name = %q, want ice_ball", got)
	}
	iceBall, ok := GetOfficialItemSprite(inventory.ItemIceBall)
	if !ok {
		t.Fatal("ice ball has no creative icon")
	}
	if iceBall == GetItemSprite16x16(inventory.ItemSnowball) {
		t.Fatal("ice ball still looks identical to a regular snowball")
	}
}

func TestJava263CatalogItemsHaveRealIcons(t *testing.T) {
	for _, item := range inventory.CreativeCatalog(inventory.CreativeAll) {
		if inventory.IsPlaceableBlock(item.ID) {
			continue // Block items use the isometric block-model renderer.
		}
		if _, ok := inventory.GetToolProperties(item.ID); ok {
			continue // Tools use their tier/type-specific renderer when no flat sprite exists.
		}
		if _, ok := GetOfficialItemSprite(item.ID); !ok {
			t.Errorf("creative item %q (%d) has no official icon and would use the generic fallback", item.Name, item.ID)
		}
	}
}

func TestFlurryMusicDiscHasDistinctPixelArtIcon(t *testing.T) {
	sprite, ok := GetOfficialItemSprite(inventory.ItemMusicDiscFlurry)
	if !ok {
		t.Fatal("Flurry music disc has no icon")
	}
	if sprite[3][7] != 0xFFFFFFFF || sprite[7][7] != 0xFF28263D {
		t.Fatalf("Flurry disc icon lacks its snowflake and center hub: top=%08x center=%08x", sprite[3][7], sprite[7][7])
	}
	if sprite == GetItemSprite16x16(inventory.ItemStick) {
		t.Fatal("Flurry music disc fell back to the generic stick icon")
	}
}

func TestBlueIceCreativeIconUsesOfficialAsset(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemBlueIce); got != "blue_ice" {
		t.Fatalf("blue ice icon texture = %q, want blue_ice", got)
	}
	if _, ok := GetOfficialImage("block/blue_ice.png"); !ok {
		t.Fatal("official Java 26.3 blue ice texture is not embedded")
	}
	icon := RenderIsometricBlock16x16(inventory.ItemBlueIce)
	visible := 0
	for y := range icon {
		for x := range icon[y] {
			if icon[y][x]>>24 != 0 {
				visible++
			}
		}
	}
	if visible == 0 {
		t.Fatal("blue ice creative block icon is empty")
	}
}

func TestRedstoneControlIconsUseOfficialBlockTextures(t *testing.T) {
	items := []int32{
		inventory.ItemStonePressurePlate, inventory.ItemOakPressurePlate,
		inventory.ItemStoneButton, inventory.ItemOakButton,
		inventory.ItemPolishedBlackstonePressurePlate, inventory.ItemPolishedBlackstoneButton,
	}
	for _, definition := range inventory.ControlBlockDefinitions() {
		items = append(items, definition.RuntimeID)
	}
	for _, id := range items {
		if Textures[id] == nil {
			t.Errorf("redstone control %d has no loaded official block texture", id)
			continue
		}
		icon := RenderIsometricBlock16x16(id)
		nonTransparent := 0
		for y := range icon {
			for x := range icon[y] {
				if icon[y][x]>>24 != 0 {
					nonTransparent++
				}
			}
		}
		if nonTransparent == 0 {
			t.Errorf("redstone control %d rendered a blank icon", id)
		}
	}
}

func TestGetItemSprite16x16(t *testing.T) {
	items := []int32{
		inventory.ItemWoodenPickaxe,
		inventory.ItemDiamondPickaxe,
		268, // Wooden Sword
		276, // Diamond Sword
		271, // Wooden Axe
		269, // Wooden Shovel
		inventory.ItemApple,
		inventory.ItemBread,
		inventory.ItemCookedPorkchop,
		inventory.ItemSteak,
		inventory.ItemDiamond,
		inventory.ItemCoal,
		inventory.ItemIronIngot,
		inventory.ItemStick,
		inventory.ItemTorch,
	}

	for _, id := range items {
		sprite := GetItemSprite16x16(id)
		nonZeroCount := 0
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				if sprite[y][x] != 0 {
					nonZeroCount++
				}
			}
		}
		if nonZeroCount < 10 {
			t.Fatalf("item %d produced empty sprite with only %d pixels", id, nonZeroCount)
		}
	}
}
