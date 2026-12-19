package inventory

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func TestLoomIsPlaceableAndCraftableFromAnyPlanks(t *testing.T) {
	definition, ok := ExtendedBlockByName("minecraft:loom")
	if !ok || definition.RuntimeID != ItemLoom || definition.Category != CreativeFunctional || !IsPlaceableBlock(ItemLoom) {
		t.Fatalf("loom definition=%+v found=%t placeable=%t", definition, ok, IsPlaceableBlock(ItemLoom))
	}
	found := false
	for _, item := range CreativeCatalog(CreativeFunctional) {
		if item.ID == ItemLoom && item.Name == "织布机" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("loom is absent from the Functional creative tab")
	}
	planks := func(name string) int32 {
		for _, item := range CreativeCatalog(CreativeAll) {
			if creativeItemRegistryName(item.ID) == name {
				return item.ID
			}
		}
		t.Fatalf("missing test plank item %s", name)
		return 0
	}
	grid := []int32{
		ItemAir, ItemString, ItemAir,
		ItemAir, ItemString, ItemAir,
		planks("minecraft:cherry_planks"), ItemOakPlanks, planks("minecraft:bamboo_planks"),
	}
	output, matched := NewCraftingManager().MatchCrafting(grid, 3)
	if !matched || output.ItemID != ItemLoom || output.Count != 1 {
		t.Fatalf("loom recipe output=%+v matched=%t", output, matched)
	}
	for facing := LoomFacingNorth; facing <= LoomFacingWest; facing++ {
		state := LoomBlockState(facing)
		gotFacing, valid := LoomStateProperties(state)
		name, props, encoded := BlockStateNBT(state)
		restored, decoded := BlockStateFromNBT(name, props)
		if !valid || gotFacing != facing || BlockItemForState(state) != ItemLoom || !encoded || !decoded || restored != state {
			t.Fatalf("loom facing %d state round trip = %d,%t %s %v -> %d,%t", facing, gotFacing, valid, name, props, restored, decoded)
		}
	}
}

func TestLoomApplyPatternUsesBannerComponentsWithoutMutatingInput(t *testing.T) {
	banner := ItemStack{ItemID: FirstColoredBannerItem + 3, Count: 2}
	output, ok := LoomApplyPattern(banner, ItemRedDye, ItemAir, "stripe_bottom")
	if !ok || output.ItemID != banner.ItemID || output.Count != 1 {
		t.Fatalf("pattern output=%+v accepted=%t", output, ok)
	}
	list, ok := output.Components.Get("minecraft:banner_patterns").(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) != 1 {
		t.Fatalf("banner patterns=%#v", output.Components.Get("minecraft:banner_patterns"))
	}
	pattern, ok := list.Elements[0].(*nbt.CompoundTag)
	if !ok || pattern.GetString("pattern") != "minecraft:stripe_bottom" || pattern.GetString("color") != "red" {
		t.Fatalf("pattern tag=%#v", list.Elements[0])
	}
	if banner.Components != nil {
		t.Fatal("loom mutated its input banner components")
	}

	// Banner patterns are reusable templates and only expose their matching pattern.
	if _, ok := LoomApplyPattern(banner, ItemBlueDye, 16131, "flower"); !ok {
		t.Fatal("flower template should allow the flower pattern")
	}
	if _, ok := LoomApplyPattern(banner, ItemBlueDye, 16131, "stripe_bottom"); ok {
		t.Fatal("flower template unexpectedly allowed a regular pattern")
	}
	if _, ok := LoomApplyPattern(ItemStack{ItemID: ItemStone, Count: 1}, ItemBlueDye, ItemAir, "cross"); ok {
		t.Fatal("non-banner input unexpectedly accepted")
	}
}

func TestLoomApplyPatternEnforcesSixLayerLimitAndPreservesOtherComponents(t *testing.T) {
	components := nbt.NewCompound()
	components.Put("minecraft:custom_name", &nbt.StringTag{Value: "kept"})
	patterns := make([]nbt.Tag, MaxLoomBannerPatterns)
	for i := range patterns {
		entry := nbt.NewCompound()
		entry.Put("pattern", &nbt.StringTag{Value: "minecraft:cross"})
		entry.Put("color", &nbt.StringTag{Value: "white"})
		patterns[i] = entry
	}
	components.Put("minecraft:banner_patterns", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: patterns})
	banner := ItemStack{ItemID: FirstColoredBannerItem, Count: 1, Components: components}
	if _, ok := LoomApplyPattern(banner, ItemWhiteDye, ItemAir, "border"); ok {
		t.Fatal("banner with six patterns unexpectedly accepted another layer")
	}
	if got := banner.Components.Get("minecraft:custom_name").(*nbt.StringTag).Value; got != "kept" {
		t.Fatalf("input custom name changed: %q", got)
	}
	short := ItemStack{ItemID: FirstColoredBannerItem, Count: 1, Components: nbt.NewCompound()}
	short.Components.Put("minecraft:custom_name", &nbt.StringTag{Value: "kept"})
	output, ok := LoomApplyPattern(short, ItemWhiteDye, ItemAir, "border")
	if !ok || output.Components.Get("minecraft:custom_name").(*nbt.StringTag).Value != "kept" {
		t.Fatalf("other components were not preserved: output=%+v accepted=%t", output, ok)
	}
}
