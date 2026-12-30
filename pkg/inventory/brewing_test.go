package inventory

import "testing"

func TestBrewingStandUsesBlazePowderAndBrewsThreeBottles(t *testing.T) {
	stand := BrewingStandBlockEntity{}
	water := WaterPotionStack()
	if !stand.InsertBottle(0, water) || !stand.InsertBottle(1, water) || !stand.InsertBottle(2, PotionStack(ItemSplashPotion, "minecraft:water")) {
		t.Fatal("failed to insert valid potion bottles")
	}
	if !stand.InsertIngredientOne(ItemStack{ItemID: ItemNetherWart, Count: 2}) || !stand.InsertIngredientOne(ItemStack{ItemID: ItemNetherWart, Count: 2}) {
		t.Fatal("failed to insert nether wart")
	}
	if !stand.InsertFuelOne(ItemStack{ItemID: ItemBlazePowder, Count: 1}) || stand.Fuel != BrewingStandFuelCapacity {
		t.Fatalf("loaded brewing fuel = %d", stand.Fuel)
	}
	if !stand.Tick() || stand.BrewTime != BrewingDurationTicks-1 || stand.Fuel != BrewingStandFuelCapacity-1 {
		t.Fatalf("brew start state = time %d, fuel %d", stand.BrewTime, stand.Fuel)
	}
	for tick := 1; tick < BrewingDurationTicks; tick++ {
		stand.Tick()
	}
	for index, want := range []string{"minecraft:awkward", "minecraft:awkward", "minecraft:awkward"} {
		if got := PotionType(stand.BottleSlots[index]); got != want {
			t.Errorf("bottle %d potion = %q, want %q", index, got, want)
		}
	}
	if stand.Ingredient.ItemID != ItemNetherWart || stand.Ingredient.Count != 1 {
		t.Fatalf("ingredient after brewing = %+v, want one nether wart", stand.Ingredient)
	}
	if stand.BrewTime != 0 {
		t.Fatalf("brew timer after completion = %d, want 0", stand.BrewTime)
	}
}

func TestBrewingStandRejectsInvalidSlotsAndDoesNotBurnWithoutRecipe(t *testing.T) {
	stand := BrewingStandBlockEntity{}
	if stand.InsertBottle(-1, WaterPotionStack()) || stand.InsertBottle(3, WaterPotionStack()) {
		t.Fatal("accepted an out-of-range bottle slot")
	}
	if stand.InsertBottle(0, ItemStack{ItemID: ItemWaterPotion, Count: 1}) {
		t.Fatal("accepted a potion item with no potion_contents component")
	}
	if stand.InsertIngredientOne(ItemStack{ItemID: ItemDirt, Count: 1}) {
		t.Fatal("accepted a non-ingredient item")
	}
	if !stand.InsertBottle(0, WaterPotionStack()) || !stand.InsertIngredientOne(ItemStack{ItemID: ItemSugar, Count: 1}) {
		t.Fatal("failed to prepare a valid ingredient with an incompatible base potion")
	}
	if !stand.InsertFuelOne(ItemStack{ItemID: ItemBlazePowder, Count: 1}) {
		t.Fatal("failed to load fuel")
	}
	if stand.Tick() || stand.Fuel != BrewingStandFuelCapacity || stand.BrewTime != 0 {
		t.Fatalf("invalid recipe burned fuel or started timer: %+v", stand)
	}
}

func TestBrewingRecipeRegistryResolvesSupportedPotionPairs(t *testing.T) {
	for _, tc := range []struct {
		potion, output string
		ingredient     int32
	}{
		{"minecraft:awkward", "minecraft:freezing", ItemIceBall},
		{"minecraft:water", "minecraft:awkward", ItemNetherWart},
		{"minecraft:water", "minecraft:weakness", ItemFermentedSpiderEye},
		{"minecraft:awkward", "minecraft:strength", ItemBlazePowder},
		{"minecraft:awkward", "minecraft:healing", ItemGlisteringMelon},
		{"minecraft:awkward", "minecraft:fire_resistance", ItemMagmaCream},
		{"minecraft:awkward", "minecraft:night_vision", ItemGoldenCarrot},
		{"minecraft:awkward", "minecraft:water_breathing", ItemPufferfish},
		{"minecraft:awkward", "minecraft:leaping", ItemRabbitFoot},
		{"minecraft:awkward", "minecraft:poison", ItemSpiderEye},
		{"minecraft:awkward", "minecraft:turtle_master", ItemTurtleHelmet},
		{"minecraft:awkward", "minecraft:swiftness", ItemSugar},
	} {
		recipe, ok := BrewingRecipeFor(tc.potion, tc.ingredient)
		if !ok || recipe.OutputPotion != tc.output {
			t.Errorf("brewing recipe %s + %d = %+v, found=%v; want %s", tc.potion, tc.ingredient, recipe, ok, tc.output)
		}
	}
	if _, ok := BrewingRecipeFor("minecraft:water", ItemSugar); ok {
		t.Fatal("allowed sugar to make swiftness from a water bottle")
	}
}

func TestBrewingRecipesForModernTrialEffects(t *testing.T) {
	for _, tc := range []struct {
		itemName, output string
	}{
		{"minecraft:stone", "minecraft:infested"},
		{"minecraft:slime_block", "minecraft:oozing"},
		{"minecraft:cobweb", "minecraft:weaving"},
		{"minecraft:breeze_rod", "minecraft:wind_charged"},
	} {
		itemID, found := ItemIDByRegistryName(tc.itemName)
		if !found {
			t.Fatalf("modern potion ingredient %s is not registered", tc.itemName)
		}
		recipe, ok := BrewingRecipeFor("minecraft:awkward", itemID)
		if !ok || recipe.OutputPotion != tc.output {
			t.Errorf("brewing recipe awkward + %s = %+v, ok=%v; want %s", tc.itemName, recipe, ok, tc.output)
		}
		stand := BrewingStandBlockEntity{BottleSlots: [3]ItemStack{PotionStack(ItemWaterPotion, "minecraft:awkward")}}
		if !stand.InsertIngredientOne(ItemStack{ItemID: itemID, Count: 1}) {
			t.Errorf("brewing stand rejected ingredient %s", tc.itemName)
		}
	}
}

func TestBrewingModifiersAndBottleForms(t *testing.T) {
	for _, tc := range []struct {
		potion     string
		ingredient int32
		want       string
	}{
		{"minecraft:freezing", ItemRedstoneDust, "minecraft:long_freezing"},
		{"minecraft:swiftness", ItemRedstoneDust, "minecraft:long_swiftness"},
		{"minecraft:healing", ItemGlowstoneDust, "minecraft:strong_healing"},
		{"minecraft:night_vision", ItemFermentedSpiderEye, "minecraft:invisibility"},
		{"minecraft:swiftness", ItemFermentedSpiderEye, "minecraft:slowness"},
	} {
		recipe, ok := BrewingRecipeFor(tc.potion, tc.ingredient)
		if !ok || recipe.OutputPotion != tc.want {
			t.Errorf("modifier %q + %d = %+v, ok=%v; want %q", tc.potion, tc.ingredient, recipe, ok, tc.want)
		}
	}
	stand := BrewingStandBlockEntity{Ingredient: ItemStack{ItemID: ItemGunpowder, Count: 1}, Fuel: 1}
	stand.BottleSlots[0] = WaterPotionStack()
	if !stand.Tick() {
		t.Fatal("expected splash conversion to start")
	}
	for tick := 1; tick < BrewingDurationTicks; tick++ {
		stand.Tick()
	}
	if got := stand.BottleSlots[0]; got.ItemID != ItemSplashPotion || PotionType(got) != "minecraft:water" {
		t.Fatalf("gunpowder result = %+v potion=%q", got, PotionType(got))
	}
	stand.Ingredient = ItemStack{ItemID: ItemDragonBreath, Count: 1}
	stand.Fuel = 1
	if !stand.Tick() {
		t.Fatal("expected dragon breath conversion to start")
	}
	for tick := 1; tick < BrewingDurationTicks; tick++ {
		stand.Tick()
	}
	if got := stand.BottleSlots[0]; got.ItemID != ItemLingeringPotion || PotionType(got) != "minecraft:water" {
		t.Fatalf("dragon breath result = %+v potion=%q", got, PotionType(got))
	}
}
