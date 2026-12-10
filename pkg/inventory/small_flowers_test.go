package inventory

import "testing"

func TestSmallFlowerRegistryAndCreativeEntries(t *testing.T) {
	flowers := []struct {
		name string
		id   int32
	}{
		{"blue_orchid", FirstSmallFlower}, {"allium", FirstSmallFlower + 1}, {"azure_bluet", FirstSmallFlower + 2},
		{"red_tulip", FirstSmallFlower + 3}, {"orange_tulip", FirstSmallFlower + 4}, {"white_tulip", FirstSmallFlower + 5},
		{"pink_tulip", FirstSmallFlower + 6}, {"oxeye_daisy", FirstSmallFlower + 7}, {"cornflower", FirstSmallFlower + 8},
		{"lily_of_the_valley", FirstSmallFlower + 9}, {"dandelion", ItemDandelion}, {"poppy", ItemPoppy},
		{"wither_rose", ItemWitherRose}, {"brown_mushroom", ItemBrownMushroom}, {"red_mushroom", ItemRedMushroom},
		{"torchflower", ItemTorchflower}, {"closed_eyeblossom", ItemClosedEyeblossom}, {"open_eyeblossom", ItemOpenEyeblossom},
		{"firefly_bush", ItemFireflyBush},
		{"crimson_fungus", ItemCrimsonFungus}, {"warped_fungus", ItemWarpedFungus},
		{"crimson_roots", ItemCrimsonRoots}, {"warped_roots", ItemWarpedRoots}, {"nether_sprouts", ItemNetherSprouts},
	}
	for _, flower := range flowers {
		definition, ok := ExtendedBlockByName("minecraft:" + flower.name)
		if !ok || definition.RuntimeID != flower.id || definition.TextureSide != flower.name || definition.Category != CreativeNatural || definition.DropRuntimeID != flower.id {
			t.Errorf("flower %s definition = %+v, %v", flower.name, definition, ok)
		}
		if !IsPlaceableBlock(flower.id) || !IsSmallFlower(flower.id) || !IsExtendedFoliage(flower.id) || !IsReplaceableBlock(flower.id) {
			t.Errorf("flower %s is missing plant block behavior", flower.name)
		}
		if got := GetBlockHardness(flower.id); got != 0 || CalculateBlockDamagePerSecond(ItemAir, flower.id) < 100 {
			t.Errorf("flower %s hardness/damage = %v/%v; want instant break", flower.name, got, CalculateBlockDamagePerSecond(ItemAir, flower.id))
		}
		found := false
		for _, item := range CreativeCatalog(CreativeNatural) {
			if item.ID == flower.id && item.Name != "" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("flower %s is missing from the Natural creative tab", flower.name)
		}
		if got := CreativeItemDisplayName(flower.id); got == "" || got == "物品 #0" {
			t.Errorf("flower %s has no display name", flower.name)
		}
	}
}

func TestMushroomStewRecipe(t *testing.T) {
	manager := NewCraftingManager()
	mushrooms := []int32{ItemBrownMushroom, ItemRedMushroom, ItemShelfMushroom}
	for i, first := range mushrooms {
		for _, second := range mushrooms[i:] {
			grid := []int32{first, ItemModernBowl, ItemAir, second}
			got, remainders, ok := manager.MatchCraftingWithRemainders(grid, 2)
			if !ok || got != (ItemStack{ItemID: ItemMushroomStew, Count: 1}) {
				t.Errorf("mushroom stew with ingredients %d/%d = %+v, matched=%v", first, second, got, ok)
				continue
			}
			if len(remainders) != len(grid) || remainders[1] != ItemModernBowl {
				t.Errorf("mushroom stew remainders = %v, want the bowl in slot 1", remainders)
			}
		}
	}
	if _, ok := manager.MatchCrafting([]int32{ItemCrimsonFungus, ItemModernBowl, ItemAir, ItemCrimsonFungus}, 2); ok {
		t.Fatal("Nether fungus matched the mushroom stew recipe, but it is not in #minecraft:mushrooms")
	}
}

func TestSuspiciousStewRecipesRetainFlowerAndReturnBowl(t *testing.T) {
	manager := NewCraftingManager()
	flowers := []int32{
		FirstSmallFlower, FirstSmallFlower + 1, FirstSmallFlower + 2, FirstSmallFlower + 3,
		FirstSmallFlower + 4, FirstSmallFlower + 5, FirstSmallFlower + 6, FirstSmallFlower + 7,
		FirstSmallFlower + 8, FirstSmallFlower + 9, ItemDandelion, ItemPoppy, ItemWitherRose,
		ItemTorchflower, ItemClosedEyeblossom, ItemOpenEyeblossom,
	}
	for _, flower := range flowers {
		grid := []ItemStack{
			{ItemID: ItemBrownMushroom, Count: 1},
			{ItemID: ItemModernBowl, Count: 1},
			{ItemID: flower, Count: 1},
			{ItemID: ItemRedMushroom, Count: 1},
		}
		got, remainders, ok := manager.MatchCraftingStacksWithRemainders(grid, 2)
		if !ok || got != (ItemStack{ItemID: ItemSuspiciousStew, Count: 1, Damage: int(flower)}) {
			t.Errorf("suspicious stew with flower %d = %+v, matched=%v", flower, got, ok)
			continue
		}
		if len(remainders) != len(grid) || remainders[1] != ItemModernBowl {
			t.Errorf("suspicious stew flower %d remainders = %v, want bowl in slot 1", flower, remainders)
		}
	}
	if _, _, ok := manager.MatchCraftingStacksWithRemainders([]ItemStack{
		{ItemID: ItemShelfMushroom, Count: 1}, {ItemID: ItemModernBowl, Count: 1},
		{ItemID: FirstSmallFlower, Count: 1}, {ItemID: ItemRedMushroom, Count: 1},
	}, 2); ok {
		t.Fatal("shelf mushroom should not match the suspicious stew recipe")
	}
}

func TestSuspiciousStewFoodAndFlowerEffects(t *testing.T) {
	definition, ok := FoodItemByID(ItemSuspiciousStew)
	if !ok || definition.Hunger != 6 || definition.Saturation != 7.2 || definition.MaxStack != 1 ||
		definition.RemainderItemID != ItemModernBowl || !definition.AlwaysEdible {
		t.Fatalf("suspicious stew definition = %+v, %v", definition, ok)
	}
	if !IsFood(ItemSuspiciousStew) || GetMaxStackSize(ItemSuspiciousStew) != 1 {
		t.Fatal("suspicious stew is not registered as a non-stackable food")
	}
	for _, tc := range []struct {
		flower int32
		id     string
		ticks  int
	}{{FirstSmallFlower + 1, EffectFireResistance, 80}, {FirstSmallFlower + 2, EffectBlindness, 160},
		{FirstSmallFlower + 8, EffectJumpBoost, 120}, {ItemPoppy, EffectNightVision, 100},
		{ItemClosedEyeblossom, EffectNausea, 140}, {ItemOpenEyeblossom, EffectBlindness, 160},
		{ItemWitherRose, EffectWither, 160}} {
		effects := SuspiciousStewEffects(int(tc.flower))
		if len(effects) != 1 || effects[0].ID != tc.id || effects[0].DurationTicks != tc.ticks {
			t.Errorf("flower %d effects = %+v, want %s for %d ticks", tc.flower, effects, tc.id, tc.ticks)
		}
	}
}

func TestSmallFlowerSoilWhitelist(t *testing.T) {
	for _, block := range []int32{ItemGrass, ItemDirt, 14205, 14206} { // grass, dirt, podzol, mycelium
		if !IsFlowerSoilBlock(block) {
			t.Errorf("flower soil block %d was rejected", block)
		}
	}
	for _, block := range []int32{0, ItemStone, ItemOakPlanks, 14204} {
		if IsFlowerSoilBlock(block) {
			t.Errorf("non-soil block %d can support a flower", block)
		}
	}
}

func TestDandelionAndPoppyDyeRecipes(t *testing.T) {
	for _, tc := range []struct {
		flower int32
		dye    int32
	}{{ItemDandelion, ItemYellowDye}, {ItemPoppy, ItemRedDye}} {
		got, ok := NewCraftingManager().MatchCrafting([]int32{tc.flower, ItemAir, ItemAir, ItemAir}, 2)
		if !ok || got != (ItemStack{ItemID: tc.dye, Count: 1}) {
			t.Errorf("flower %d dye recipe = %+v, matched=%v; want one dye %d", tc.flower, got, ok, tc.dye)
		}
	}
}
