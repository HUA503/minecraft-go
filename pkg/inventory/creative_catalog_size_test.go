package inventory

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// expectedCreativeCatalogSize tracks item entries and component-backed stacks
// intentionally surfaced in the local creative search catalog.
const expectedCreativeCatalogSize = 1680

func TestIceBallCreativeEntry(t *testing.T) {
	definition, ok := ModernCreativeItemByID(ItemIceBall)
	if !ok || definition.Name != "minecraft:ice_ball" || definition.Category != CreativeCombat || definition.MaxStack != 16 {
		t.Fatalf("ice ball definition=%+v found=%v", definition, ok)
	}
	results := SearchCreativeCatalog(CreativeCombat, "minecraft:ice_ball")
	if len(results) != 1 || results[0].ID != ItemIceBall || GetMaxStackSize(ItemIceBall) != 16 {
		t.Fatalf("ice ball search results=%+v", results)
	}
}

func TestFrostbiteSpawnEggIsPresentInCreativeCatalog(t *testing.T) {
	var found bool
	for _, item := range CreativeCatalog(CreativeSpawnEggs) {
		definition, ok := SpawnEggByID(item.ID)
		if ok && definition.EntityName == "frostbite" {
			found = true
			if item.Category != CreativeSpawnEggs || definition.DisplayName != "冻尸刷怪蛋" {
				t.Fatalf("frostbite spawn egg = item %+v, definition %+v", item, definition)
			}
			break
		}
	}
	if !found {
		t.Fatal("26.4 frostbite spawn egg is missing from the creative catalog")
	}
}

func TestOperatorCreativeCatalogMatchesJava264OrderAndStaysOutOfSearchAll(t *testing.T) {
	want := []string{
		"minecraft:command_block", "minecraft:chain_command_block", "minecraft:repeating_command_block",
		"minecraft:command_block_minecart", "minecraft:jigsaw", "minecraft:structure_block",
		"minecraft:structure_void", "minecraft:barrier", "minecraft:debug_stick", "minecraft:light",
		"minecraft:knowledge_book", "minecraft:petrified_oak_slab",
	}
	operatorItems := CreativeCatalog(CreativeOperator)
	if len(operatorItems) != len(want) {
		t.Fatalf("operator tab has %d items, want %d", len(operatorItems), len(want))
	}
	for i, item := range operatorItems {
		if got := creativeItemRegistryName(item.ID); got != want[i] || item.Category != CreativeOperator {
			t.Errorf("operator item %d = %q, category %d; want %q in operator tab", i, got, item.Category, want[i])
		}
		if got := CreativeStackDisplayName(ItemStack{ItemID: item.ID, Count: 1}); got != item.Name {
			t.Errorf("operator item tooltip name = %q, want %q", got, item.Name)
		}
		for _, ordinary := range CreativeCatalogView(CreativeAll) {
			if ordinary.ID == item.ID {
				t.Errorf("operator-only item %q leaked into Search Items", want[i])
				break
			}
		}
	}
}

func TestCreativeCatalogHasExpectedSize(t *testing.T) {
	if got := len(CreativeCatalogView(CreativeAll)); got != expectedCreativeCatalogSize {
		t.Fatalf("creative catalog has %d items, want %d", got, expectedCreativeCatalogSize)
	}
}

func TestCreativePotionVariantsCreateDistinctComponentStacks(t *testing.T) {
	variants := creativePotionItems()
	const potionTypesPerBottle = 47
	if len(variants) != 3*potionTypesPerBottle || len(creativePotionVariants) != 3*potionTypesPerBottle {
		t.Fatalf("creative potion variants=%d, want %d", len(variants), 3*potionTypesPerBottle)
	}
	seen := make(map[string]struct{}, len(variants))
	for _, item := range variants {
		variant, isPotion := creativePotionVariantByID(item.ID)
		if item.Category != CreativeFood || !isPotion || item.ID == ItemWaterPotion {
			t.Fatalf("invalid potion picker item: %+v", item)
		}
		name := creativeItemRegistryName(item.ID)
		if _, exists := seen[name]; exists {
			t.Fatalf("duplicate creative potion key %q", name)
		}
		seen[name] = struct{}{}
		stack := CreativeStackFromItem(item, 1)
		if stack.ItemID != variant.itemID || stack.Count != 1 || PotionType(stack) != variant.potion {
			t.Errorf("creative potion %s produced wrong stack: %+v", variant.potion, stack)
		}
		if got := CreativeStackDisplayName(stack); got != item.Name {
			t.Errorf("creative potion %s display name=%q, want %q", variant.potion, got, item.Name)
		}
	}
	for _, category := range []CreativeCategory{CreativeAll, CreativeFood} {
		for _, variant := range variants {
			found := false
			for _, item := range CreativeCatalog(category) {
				if item.ID == variant.ID {
					found = true
					break
				}
			}
			if !found {
				entry, _ := creativePotionVariantByID(variant.ID)
				t.Errorf("potion %s absent from category %d", entry.potion, category)
			}
		}
	}
	if matches := SearchCreativeCatalog(CreativeFood, "freezing"); len(matches) != 6 || matches[0].ID != creativePotionVariantID(4) {
		t.Fatalf("search for the 26.4 freezing potion returned %#v", matches)
	}
	if matches := SearchCreativeCatalog(CreativeFood, "long_freezing"); len(matches) != 3 {
		t.Fatalf("search for the 26.4 long freezing potion returned %#v", matches)
	}
	if matches := SearchCreativeCatalog(CreativeFood, "minecraft:potion"); len(matches) != potionTypesPerBottle+1 {
		t.Fatalf("search for minecraft:potion returned %d entries, want %d regular potion stacks", len(matches), potionTypesPerBottle+1)
	}
	if name, ok := ItemRegistryName(creativePotionVariantID(0)); !ok || name != "minecraft:potion" {
		t.Fatalf("picker key exposed as item registry name %q, ok=%t", name, ok)
	}
	for _, itemID := range []int32{ItemWaterPotion, ItemSplashPotion, ItemLingeringPotion} {
		if got := len(SearchCreativeCatalog(CreativeFood, creativeItemRegistryName(itemID))); got != potionTypesPerBottle+1 {
			t.Errorf("search for %s returned %d entries, want %d", creativeItemRegistryName(itemID), got, potionTypesPerBottle+1)
		}
	}
}

func TestCreativeCatalogHasUniqueRegistryItems(t *testing.T) {
	for _, category := range []CreativeCategory{
		CreativeAll, CreativeBlocks, CreativeDecoration, CreativeNatural, CreativeFunctional,
		CreativeRedstone, CreativeTools, CreativeCombat, CreativeFood, CreativeMaterials, CreativeSpawnEggs, CreativeOperator,
	} {
		seen := make(map[string]int32)
		for _, item := range CreativeCatalog(category) {
			name := creativeItemRegistryName(item.ID)
			if previous, exists := seen[name]; exists {
				t.Errorf("creative category %d repeats %s as runtime IDs %d and %d", category, name, previous, item.ID)
			}
			seen[name] = item.ID
		}
	}
	foundFarmland := false
	for _, item := range CreativeCatalog(CreativeNatural) {
		if item.ID == 60 && creativeItemRegistryName(item.ID) == "minecraft:farmland" {
			foundFarmland = true
			break
		}
	}
	if !foundFarmland {
		t.Fatal("farmland is missing from the Natural creative tab")
	}
}

func TestShulkerBoxItemsAreCataloguedPlaceableAndNonStackable(t *testing.T) {
	items := CreativeCatalogView(CreativeFunctional)
	want := []int32{ItemShulkerBox}
	for id := FirstDyedShulkerBox; id <= LastDyedShulkerBox; id++ {
		want = append(want, id)
	}
	for _, id := range want {
		name, ok := ItemRegistryName(id)
		if !ok {
			t.Fatalf("shulker runtime ID %d has no registry name", id)
		}
		definition, exists := ExtendedBlockByID(id)
		if !exists || definition.Name != name {
			t.Fatalf("shulker definition for %d = %+v, exists=%v; registry=%q", id, definition, exists, name)
		}
		if !IsPlaceableBlock(id) || GetMaxStackSize(id) != 1 {
			t.Errorf("shulker %s placeable=%v max stack=%d; want placeable, stack 1", name, IsPlaceableBlock(id), GetMaxStackSize(id))
		}
		found := false
		for _, item := range items {
			if item.ID == id {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Functional creative tab is missing %s", name)
		}
	}
}

func TestCopperBulbsCatalogStatesAndVanillaPaletteRoundTrip(t *testing.T) {
	items := CreativeCatalogView(CreativeFunctional)
	for oxidation := int32(0); oxidation < 4; oxidation++ {
		itemID := FirstCopperBulbItem + oxidation
		name, ok := ItemRegistryName(itemID)
		if !ok || !strings.HasSuffix(name, "_bulb") {
			t.Fatalf("copper bulb item %d registry=(%q,%t)", itemID, name, ok)
		}
		found := false
		for _, item := range items {
			found = found || item.ID == itemID
		}
		if !found || !IsPlaceableBlock(itemID) {
			t.Errorf("functional catalog/placeable lookup misses %s", name)
		}
		for _, lit := range []bool{false, true} {
			for _, powered := range []bool{false, true} {
				state := CopperBulbBlockState(itemID, lit, powered)
				gotItem, gotLit, gotPowered, valid := CopperBulbStateProperties(state)
				if !valid || gotItem != itemID || gotLit != lit || gotPowered != powered || BlockItemForState(state) != itemID {
					t.Fatalf("copper bulb state %d decoded=(%d,%t,%t,%t)", state, gotItem, gotLit, gotPowered, valid)
				}
				blockName, properties, valid := BlockStateNBT(state)
				if !valid || blockName != name {
					t.Fatalf("state %d palette=(%q,%v,%t), want %q", state, blockName, properties, valid, name)
				}
				parsed, valid := BlockStateFromNBT(blockName, properties)
				if !valid || parsed != state {
					t.Errorf("palette round trip %s %v = (%d,%t), want %d", blockName, properties, parsed, valid, state)
				}
			}
		}
	}
}

func TestWoodSignVariantsAreListedWithVanillaIconsAndStackLimits(t *testing.T) {
	woods := []string{"oak", "spruce", "birch", "jungle", "acacia", "dark_oak", "mangrove", "cherry", "pale_oak", "poplar", "bamboo", "crimson", "warped"}
	for index, wood := range woods {
		for hanging := 0; hanging < 2; hanging++ {
			suffix, texture, label := "_sign", "sign", "告示牌"
			if hanging == 1 {
				suffix, texture, label = "_hanging_sign", "hanging_sign", "悬挂式告示牌"
			}
			name := "minecraft:" + wood + suffix
			id := FirstSignItem + int32(index*2+hanging)
			definition, ok := ModernCreativeItemByID(id)
			if !ok || definition.Name != name || definition.Texture != wood+"_"+texture || definition.Category != CreativeFunctional || definition.MaxStack != 16 {
				t.Errorf("sign item %s definition=%+v present=%t", name, definition, ok)
			}
			if got, ok := ItemRegistryName(id); !ok || got != name {
				t.Errorf("sign item %d registry name=(%q,%t), want %q", id, got, ok, name)
			}
			if got := CreativeItemDisplayName(id); !strings.Contains(got, label) {
				t.Errorf("sign item %s display name=%q", name, got)
			}
			if !IsPlaceableBlock(id) {
				t.Errorf("sign item %s is not placeable", name)
			}
		}
	}
}

func TestCreativeTabDirectNameMappingAudit(t *testing.T) {
	total, missing, familySelectors := 0, 0, 0
	wantUnmatched := map[CreativeCategory]int{
		CreativeBlocks: 0, CreativeDecoration: 0, CreativeNatural: 0, CreativeFunctional: 0,
		CreativeRedstone: 0, CreativeTools: 0, CreativeCombat: 0, CreativeFood: 0,
		CreativeMaterials: 0, CreativeSpawnEggs: 0,
	}
	wantFamilySelectors := map[CreativeCategory]int{
		CreativeDecoration: 10, CreativeNatural: 0, CreativeFunctional: 4,
		CreativeRedstone: 2, CreativeFood: 0,
	}
	for _, category := range []CreativeCategory{
		CreativeBlocks, CreativeDecoration, CreativeNatural, CreativeFunctional,
		CreativeRedstone, CreativeTools, CreativeCombat, CreativeFood, CreativeMaterials, CreativeSpawnEggs,
	} {
		catalog := CreativeCatalog(category)
		categoryMissing, categoryFamilies := 0, 0
		for _, name := range vanillaCreativeTabOrder[category] {
			total++
			if variants := creativeFamilyVariantRegistryNames(name); len(variants) > 0 {
				categoryFamilies++
				familyComplete := true
				for _, variant := range variants {
					found := false
					for _, item := range catalog {
						if creativeItemRegistryName(item.ID) == variant {
							found = true
							break
						}
					}
					if !found {
						familyComplete = false
						t.Errorf("creative family selector %s in category %d is missing %s", name, category, variant)
					}
				}
				if !familyComplete {
					categoryMissing++
				}
				continue
			}
			found := false
			for _, item := range catalog {
				if creativeItemRegistryName(item.ID) == name {
					found = true
					break
				}
			}
			if !found {
				categoryMissing++
				t.Logf("missing creative reference: category=%d name=%s", category, name)
			}
		}
		t.Logf("creative category %d: references=%d, unmapped=%d, family selectors=%d", category, len(vanillaCreativeTabOrder[category]), categoryMissing, categoryFamilies)
		missing += categoryMissing
		familySelectors += categoryFamilies
		if categoryMissing != wantUnmatched[category] {
			t.Errorf("category %d has %d unmapped direct references, want %d", category, categoryMissing, wantUnmatched[category])
		}
		if categoryFamilies != wantFamilySelectors[category] {
			t.Errorf("category %d has %d unmapped family selectors, want %d", category, categoryFamilies, wantFamilySelectors[category])
		}
	}
	if total != 1572 || missing != 0 {
		t.Errorf("direct creative tab selector references=%d unmatched=%d, want 1572 selectors and no unmapped direct items", total, missing)
	}
	if familySelectors != 16 {
		t.Errorf("expanded family selectors=%d, want 16; their concrete variants must be present in each tab", familySelectors)
	}
}

func TestJava264CombatIncrementHasCanonicalTabOrder(t *testing.T) {
	const name = "minecraft:ice_ball"
	order := vanillaCreativeTabOrder[CreativeCombat]
	index := func(want string) int {
		for i, got := range order {
			if got == want {
				return i
			}
		}
		return -1
	}
	iceBall, windCharge, bow := index(name), index("minecraft:wind_charge"), index("minecraft:bow")
	if iceBall < 0 || windCharge < 0 || bow < 0 || !(windCharge < iceBall && iceBall < bow) {
		t.Fatalf("Combat order wind_charge=%d ice_ball=%d bow=%d; want wind_charge < ice_ball < bow", windCharge, iceBall, bow)
	}
	if matches := SearchCreativeCatalog(CreativeCombat, name); len(matches) != 1 || matches[0].ID != ItemIceBall {
		t.Fatalf("Java 26.4 direct Combat item %q not mapped: %+v", name, matches)
	}
}

func TestArmorStandIsAvailableInFunctionalCreativeTab(t *testing.T) {
	definition, ok := ModernCreativeItemByID(ItemArmorStand)
	if !ok || definition.Name != "minecraft:armor_stand" || definition.Category != CreativeFunctional || definition.MaxStack != 16 {
		t.Fatalf("armor stand definition = %+v, ok=%t", definition, ok)
	}
	if got := GetMaxStackSize(ItemArmorStand); got != 16 {
		t.Fatalf("armor stand max stack size = %d, want 16", got)
	}
	found := false
	for _, item := range CreativeCatalog(CreativeFunctional) {
		if item.ID == ItemArmorStand {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("armor stand is missing from the Functional creative tab")
	}
}

func TestCreativeFamilyVariantCoverageAudit(t *testing.T) {
	byName := make(map[string]CreativeItem)
	for _, item := range CreativeCatalog(CreativeAll) {
		byName[creativeItemRegistryName(item.ID)] = item
	}
	missingVariants := 0
	for _, category := range []CreativeCategory{CreativeDecoration, CreativeFunctional, CreativeRedstone} {
		for _, selector := range vanillaCreativeTabOrder[category] {
			for _, name := range creativeFamilyVariantRegistryNames(selector) {
				if _, ok := byName[name]; !ok {
					t.Errorf("creative family %s references unavailable item %s", selector, name)
					missingVariants++
				}
			}
		}
	}
	if missingVariants != 0 {
		t.Fatalf("%d dynamically expanded creative items are unavailable", missingVariants)
	}
}

func TestColoredBannerItemsArePlacedAndSavedAsJavaStates(t *testing.T) {
	for color := int32(0); color < 16; color++ {
		itemID := FirstColoredBannerItem + color
		definition, ok := ModernCreativeItemByID(itemID)
		if !ok || definition.Name != "minecraft:"+cushionColors[color].name+"_banner" || definition.MaxStack != 16 || GetMaxStackSize(itemID) != 16 {
			t.Fatalf("colored banner definition %d = %+v, ok=%v", itemID, definition, ok)
		}
		if !IsPlaceableBlock(itemID) {
			t.Errorf("banner %s is not placeable", definition.Name)
		}
		for rotation := 0; rotation < 16; rotation++ {
			state := ColoredBannerBlockState(itemID, rotation, false, 0)
			name, props, encoded := BlockStateNBT(state)
			restored, decoded := BlockStateFromNBT(name, props)
			if !encoded || !decoded || restored != state || name != definition.Name || props["rotation"] != strconv.Itoa(rotation) || BlockItemForState(state) != itemID {
				t.Errorf("banner state round trip item=%s rotation=%d: (%q,%v,%v) restored=%d,%v", definition.Name, rotation, name, props, encoded, restored, decoded)
			}
		}
		for facing := SignFacingNorth; facing <= SignFacingEast; facing++ {
			state := ColoredBannerBlockState(itemID, 0, true, facing)
			name, props, encoded := BlockStateNBT(state)
			restored, decoded := BlockStateFromNBT(name, props)
			if !encoded || !decoded || restored != state || name != strings.TrimSuffix(definition.Name, "_banner")+"_wall_banner" || BlockItemForState(state) != itemID {
				t.Errorf("wall banner round trip item=%s facing=%d: (%q,%v,%v) restored=%d,%v", definition.Name, facing, name, props, encoded, restored, decoded)
			}
		}
	}
}

func TestCreativeColorFamiliesHaveAllSixteenConcreteVariants(t *testing.T) {
	families := []struct {
		category CreativeCategory
		suffix   string
	}{
		{CreativeDecoration, "_wool"}, {CreativeDecoration, "_wool_stairs"},
		{CreativeDecoration, "_carpet"}, {CreativeDecoration, "_terracotta"},
		{CreativeDecoration, "_concrete"}, {CreativeDecoration, "_concrete_stairs"},
		{CreativeDecoration, "_concrete_powder"}, {CreativeDecoration, "_glazed_terracotta"},
		{CreativeDecoration, "_shulker_box"}, {CreativeFunctional, "_shulker_box"},
		{CreativeRedstone, "_wool"},
	}
	for _, family := range families {
		catalog := make(map[string]struct{})
		for _, item := range CreativeCatalog(family.category) {
			catalog[creativeItemRegistryName(item.ID)] = struct{}{}
		}
		for _, color := range cushionColors {
			name := "minecraft:" + color.name + family.suffix
			if _, ok := catalog[name]; !ok {
				t.Errorf("creative category %d is missing expanded family variant %s", family.category, name)
			}
		}
	}
}

func TestNaturalSeedItemsAreCataloguedWithVanillaNames(t *testing.T) {
	want := map[string]int32{
		"minecraft:pumpkin_seeds":     ItemPumpkinSeeds,
		"minecraft:melon_seeds":       ItemMelonSeeds,
		"minecraft:torchflower_seeds": ItemTorchflowerSeeds,
		"minecraft:pitcher_pod":       ItemPitcherPod,
	}
	for name, id := range want {
		matches := SearchCreativeCatalog(CreativeNatural, name)
		if len(matches) != 1 || matches[0].ID != id || GetMaxStackSize(id) != 64 {
			t.Errorf("Natural item %s mapping = %#v, max stack=%d; want runtime ID %d and stack size 64", name, matches, GetMaxStackSize(id), id)
		}
	}
	for _, id := range []int32{ItemBrownMushroomBlock, ItemRedMushroomBlock} {
		minimum, maximum := BlockDropCountRange(id)
		if minimum != 0 || maximum != 2 {
			t.Errorf("giant mushroom block %d drop range = %d..%d, want 0..2 mushrooms", id, minimum, maximum)
		}
	}
}

func TestNaturalSolidBlockFamiliesAreCatalogued(t *testing.T) {
	want := map[string]int32{
		"minecraft:carved_pumpkin":       ItemCarvedPumpkin,
		"minecraft:mushroom_stem":        ItemMushroomStem,
		"minecraft:brown_mushroom_block": ItemBrownMushroomBlock,
		"minecraft:red_mushroom_block":   ItemRedMushroomBlock,
		"minecraft:mangrove_roots":       ItemMangroveRoots,
		"minecraft:hanging_roots":        ItemHangingRoots,
	}
	for name, id := range want {
		matches := SearchCreativeCatalog(CreativeNatural, name)
		if len(matches) != 1 || matches[0].ID != id || !IsPlaceableBlock(id) || GetMaxStackSize(id) != 64 {
			t.Errorf("Natural block %s mapping = %#v, placeable=%v, max stack=%d; want runtime ID %d", name, matches, IsPlaceableBlock(id), GetMaxStackSize(id), id)
		}
		definition, ok := ExtendedBlockByID(id)
		if !ok || definition.Name != name {
			t.Errorf("Natural block %s definition = %+v, present=%v", name, definition, ok)
		}
	}
}

func TestAllDyedBundleVariantsAreCatalogued(t *testing.T) {
	variants := 0
	catalogNames := make(map[string]bool)
	for _, item := range CreativeCatalog(CreativeTools) {
		catalogNames[creativeItemRegistryName(item.ID)] = true
	}
	for _, definition := range ModernCreativeItemDefinitions() {
		if !strings.HasSuffix(definition.Name, "_bundle") {
			continue
		}
		variants++
		if definition.Category != CreativeTools || GetMaxStackSize(definition.RuntimeID) != 1 {
			t.Errorf("dyed bundle %s has category/max stack %d/%d", definition.Name, definition.Category, GetMaxStackSize(definition.RuntimeID))
		}
		if !catalogNames[definition.Name] {
			t.Errorf("dyed bundle %s is absent from the Tools & Utilities tab", definition.Name)
		}
	}
	if variants != 16 {
		t.Fatalf("catalogued dyed bundle colors = %d, want 16", variants)
	}
}

func TestAllJava264MusicDiscsAreCataloguedAndNonStackable(t *testing.T) {
	discCount := 0
	for _, definition := range ModernCreativeItemDefinitions() {
		if !strings.HasPrefix(definition.Name, "minecraft:music_disc_") {
			continue
		}
		discCount++
		if definition.Category != CreativeTools || definition.MaxStack != 1 || GetMaxStackSize(definition.RuntimeID) != 1 {
			t.Errorf("music disc %s has category/max stack %d/%d", definition.Name, definition.Category, GetMaxStackSize(definition.RuntimeID))
		}
		found := false
		for _, item := range CreativeCatalog(CreativeTools) {
			if creativeItemRegistryName(item.ID) == definition.Name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("music disc %s is absent from the Tools & Utilities tab", definition.Name)
		}
	}
	if discCount != 23 {
		t.Fatalf("catalogued Java music discs = %d, want 23", discCount)
	}
}

func TestJava264SpawnEggCatalogIncludesEveryConcreteVariant(t *testing.T) {
	eggs := SpawnEggDefinitions()
	if len(eggs) != 87 {
		t.Fatalf("spawn egg definitions = %d, want all 87 Java 26.4 variants", len(eggs))
	}
	seenNames := make(map[string]bool, len(eggs))
	seenIDs := make(map[int32]bool, len(eggs))
	for _, egg := range eggs {
		if egg.RuntimeID == 0 || egg.EntityName == "" || egg.Texture != egg.EntityName+"_spawn_egg" || seenNames[egg.EntityName] || seenIDs[egg.RuntimeID] {
			t.Errorf("invalid or duplicate spawn egg definition: %+v", egg)
		}
		if !strings.HasSuffix(egg.DisplayName, "刷怪蛋") {
			t.Errorf("spawn egg %s is missing its localized label: %q", egg.EntityName, egg.DisplayName)
		}
		seenNames[egg.EntityName], seenIDs[egg.RuntimeID] = true, true
	}
}

func TestSpawnTabBlockItemsArePlaceableAndRemainInert(t *testing.T) {
	for _, test := range []struct {
		id   int32
		name string
	}{
		{ItemTrialSpawner, "minecraft:trial_spawner"},
		{ItemCreakingHeart, "minecraft:creaking_heart"},
	} {
		definition, ok := ExtendedBlockByID(test.id)
		if !ok || definition.Name != test.name || definition.Category != CreativeSpawnEggs {
			t.Errorf("block item %s definition = %+v, found=%t", test.name, definition, ok)
		}
		if !IsPlaceableBlock(test.id) || GetMaxStackSize(test.id) != 64 {
			t.Errorf("block item %s is not placeable or has wrong stack size", test.name)
		}
		minDrop, maxDrop := BlockDropCountRange(test.id)
		if !definition.DropsNothing || minDrop != 0 || maxDrop != 0 {
			t.Errorf("inert special block %s should not create unsupported drops", test.name)
		}
	}
}

func TestMobArmorItemsAreInCreativeCombatCatalog(t *testing.T) {
	for _, item := range []struct {
		id   int32
		name string
	}{
		{ItemLeatherHorseArmor, "minecraft:leather_horse_armor"},
		{ItemCopperHorseArmor, "minecraft:copper_horse_armor"},
		{ItemIronHorseArmor, "minecraft:iron_horse_armor"},
		{ItemGoldenHorseArmor, "minecraft:golden_horse_armor"},
		{ItemDiamondHorseArmor, "minecraft:diamond_horse_armor"},
		{ItemNetheriteHorseArmor, "minecraft:netherite_horse_armor"},
		{ItemWolfArmor, "minecraft:wolf_armor"},
		{ItemCopperNautilusArmor, "minecraft:copper_nautilus_armor"},
		{ItemIronNautilusArmor, "minecraft:iron_nautilus_armor"},
		{ItemGoldenNautilusArmor, "minecraft:golden_nautilus_armor"},
		{ItemDiamondNautilusArmor, "minecraft:diamond_nautilus_armor"},
		{ItemNetheriteNautilusArmor, "minecraft:netherite_nautilus_armor"},
		{ItemTotemOfUndying, "minecraft:totem_of_undying"},
	} {
		definition, ok := ModernCreativeItemByID(item.id)
		if !ok || definition.Name != item.name || definition.Category != CreativeCombat || definition.MaxStack != 1 {
			t.Errorf("modern item %d = %+v, want combat item %s with stack limit 1", item.id, definition, item.name)
		}
		if got := GetMaxStackSize(item.id); got != 1 {
			t.Errorf("item %s stack size = %d, want 1", item.name, got)
		}
	}
}

func TestRemainingCombatCatalogItemsAndStackLimits(t *testing.T) {
	for _, item := range []struct {
		id       int32
		name     string
		maxStack int
	}{
		{ItemShield, "minecraft:shield", 1},
		{ItemEndCrystal, "minecraft:end_crystal", 64},
		{ItemWindCharge, "minecraft:wind_charge", 64},
		{ItemCrossbow, "minecraft:crossbow", 1},
		{ItemSpectralArrow, "minecraft:spectral_arrow", 64},
		{ItemTippedArrow, "minecraft:tipped_arrow", 64},
	} {
		definition, ok := ModernCreativeItemByID(item.id)
		if !ok || definition.Name != item.name || definition.Category != CreativeCombat || definition.MaxStack != item.maxStack {
			t.Errorf("modern item %d = %+v, want combat item %s with stack limit %d", item.id, definition, item.name, item.maxStack)
		}
		if got := GetMaxStackSize(item.id); got != item.maxStack {
			t.Errorf("item %s stack size = %d, want %d", item.name, got, item.maxStack)
		}
	}
}

func TestCreativeDisplayNamesResolveLegacyAliases(t *testing.T) {
	for _, id := range []int32{37, 38, 150, 159, 168} {
		if got := CreativeItemDisplayName(id); got == "" || got == fmt.Sprintf("物品 #%d", id) {
			t.Errorf("legacy alias %d has no canonical display name: %q", id, got)
		}
	}
}

func TestCreativeDisplayNameLookupDoesNotRebuildCatalog(t *testing.T) {
	if got := CreativeItemDisplayName(ItemStone); got != "石头" {
		t.Fatalf("stone display name = %q, want 石头", got)
	}
	allocations := testing.AllocsPerRun(100, func() {
		if got := CreativeItemDisplayName(ItemStone); got != "石头" {
			t.Fatalf("stone display name = %q, want 石头", got)
		}
	})
	if allocations != 0 {
		t.Fatalf("cached display-name lookup allocated %.2f objects per call, want 0", allocations)
	}
}

func TestCreativeCatalogPublicResultsDoNotExposeCachedStorage(t *testing.T) {
	items := CreativeCatalog(CreativeAll)
	if len(items) == 0 {
		t.Fatal("creative catalog is empty")
	}
	original := CreativeCatalogView(CreativeAll)[0]
	items[0].Name = "mutated"
	if got := CreativeCatalogView(CreativeAll)[0]; got != original {
		t.Fatalf("public catalog mutation changed cached view: got %+v, want %+v", got, original)
	}

	results := SearchCreativeCatalog(CreativeAll, "stone")
	if len(results) == 0 {
		t.Fatal("stone search returned no results")
	}
	results[0].Name = "mutated"
	if got := SearchCreativeCatalogView(CreativeAll, "stone")[0].Name; got == "mutated" {
		t.Fatal("public search mutation changed cached search results")
	}
}

func TestCreativeCatalogViewsAreCachedWithoutAllocations(t *testing.T) {
	CreativeCatalogView(CreativeAll)
	SearchCreativeCatalogView(CreativeAll, "stone")
	for name, lookup := range map[string]func() []CreativeItem{
		"catalog": func() []CreativeItem { return CreativeCatalogView(CreativeAll) },
		"search":  func() []CreativeItem { return SearchCreativeCatalogView(CreativeAll, "stone") },
	} {
		allocations := testing.AllocsPerRun(100, func() { _ = lookup() })
		if allocations != 0 {
			t.Errorf("cached %s view allocated %.2f objects per call, want 0", name, allocations)
		}
	}
}
