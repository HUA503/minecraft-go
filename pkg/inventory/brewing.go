package inventory

import "strings"

// BrewingStandFuelCapacity matches the number of brewing operations one blaze
// powder can fund in Java Edition.
const BrewingStandFuelCapacity = 20

const BrewingDurationTicks = 400

// BrewingRecipe transforms one named potion type when its ingredient is brewed.
type BrewingRecipe struct {
	InputPotion  string
	IngredientID int32
	OutputPotion string
	OutputItemID int32
}

var brewingRecipes = []BrewingRecipe{
	{InputPotion: "minecraft:awkward", IngredientID: ItemIceBall, OutputPotion: "minecraft:freezing"},
	{InputPotion: "minecraft:water", IngredientID: ItemNetherWart, OutputPotion: "minecraft:awkward"},
	{InputPotion: "minecraft:water", IngredientID: ItemFermentedSpiderEye, OutputPotion: "minecraft:weakness"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemBlazePowder, OutputPotion: "minecraft:strength"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemGhastTear, OutputPotion: "minecraft:regeneration"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemGlisteringMelon, OutputPotion: "minecraft:healing"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemMagmaCream, OutputPotion: "minecraft:fire_resistance"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemGoldenCarrot, OutputPotion: "minecraft:night_vision"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemPufferfish, OutputPotion: "minecraft:water_breathing"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemRabbitFoot, OutputPotion: "minecraft:leaping"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemSpiderEye, OutputPotion: "minecraft:poison"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemTurtleHelmet, OutputPotion: "minecraft:turtle_master"},
	{InputPotion: "minecraft:awkward", IngredientID: ItemSugar, OutputPotion: "minecraft:swiftness"},
}

// BrewingRecipeFor resolves a base potion and ingredient to its result.
func BrewingRecipeFor(potion string, ingredientID int32) (BrewingRecipe, bool) {
	if potion == "minecraft:awkward" {
		if output, ok := modernPotionRecipeOutput(ingredientID); ok {
			return BrewingRecipe{InputPotion: potion, IngredientID: ingredientID, OutputPotion: output}, true
		}
	}
	for _, recipe := range brewingRecipes {
		if recipe.InputPotion == potion && recipe.IngredientID == ingredientID {
			return recipe, true
		}
	}
	if ingredientID == ItemRedstoneDust && canExtendPotion(potion) && !strings.HasPrefix(potion, "minecraft:long_") {
		return BrewingRecipe{InputPotion: potion, IngredientID: ingredientID, OutputPotion: strings.Replace(potion, "minecraft:", "minecraft:long_", 1)}, true
	}
	if ingredientID == ItemGlowstoneDust && canStrengthenPotion(potion) && !strings.HasPrefix(potion, "minecraft:strong_") {
		return BrewingRecipe{InputPotion: potion, IngredientID: ingredientID, OutputPotion: strings.Replace(potion, "minecraft:", "minecraft:strong_", 1)}, true
	}
	if ingredientID == ItemFermentedSpiderEye {
		corrupted := map[string]string{
			"minecraft:night_vision": "minecraft:invisibility", "minecraft:long_night_vision": "minecraft:long_invisibility",
			"minecraft:healing": "minecraft:harming", "minecraft:strong_healing": "minecraft:strong_harming",
			"minecraft:swiftness": "minecraft:slowness", "minecraft:long_swiftness": "minecraft:long_slowness", "minecraft:strong_swiftness": "minecraft:slowness",
			"minecraft:leaping": "minecraft:slowness", "minecraft:long_leaping": "minecraft:long_slowness", "minecraft:strong_leaping": "minecraft:slowness",
			"minecraft:poison": "minecraft:harming", "minecraft:long_poison": "minecraft:harming", "minecraft:strong_poison": "minecraft:strong_harming",
		}
		if output, ok := corrupted[potion]; ok {
			return BrewingRecipe{InputPotion: potion, IngredientID: ingredientID, OutputPotion: output}, true
		}
	}
	if ingredientID == ItemGunpowder && strings.HasPrefix(potion, "minecraft:") {
		return BrewingRecipe{InputPotion: potion, IngredientID: ingredientID, OutputPotion: potion, OutputItemID: ItemSplashPotion}, true
	}
	if ingredientID == ItemDragonBreath && strings.HasPrefix(potion, "minecraft:") {
		return BrewingRecipe{InputPotion: potion, IngredientID: ingredientID, OutputPotion: potion, OutputItemID: ItemLingeringPotion}, true
	}
	return BrewingRecipe{}, false
}

func modernPotionRecipeOutput(ingredientID int32) (string, bool) {
	for _, recipe := range []struct {
		itemName string
		output   string
	}{
		{"minecraft:stone", "minecraft:infested"},
		{"minecraft:slime_block", "minecraft:oozing"},
		{"minecraft:cobweb", "minecraft:weaving"},
		{"minecraft:breeze_rod", "minecraft:wind_charged"},
	} {
		if itemID, ok := ItemIDByRegistryName(recipe.itemName); ok && ingredientID == itemID {
			return recipe.output, true
		}
	}
	return "", false
}

// BrewingStandBlockEntity stores the station's three potion bottles, ingredient,
// blaze-powder fuel and in-progress brew timer.
type BrewingStandBlockEntity struct {
	BottleSlots [3]ItemStack
	Ingredient  ItemStack
	Fuel        int
	BrewTime    int
}

// InsertBottle puts one potion bottle in an empty bottle slot.
func (b *BrewingStandBlockEntity) InsertBottle(index int, stack ItemStack) bool {
	if b == nil || index < 0 || index >= len(b.BottleSlots) || !IsPotionItem(stack.ItemID) || stack.Count != 1 || PotionType(stack) == "" ||
		!b.BottleSlots[index].IsEmpty() {
		return false
	}
	b.BottleSlots[index] = cloneBrewingStack(stack)
	return true
}

// InsertIngredientOne puts one brew ingredient into the stand's ingredient slot.
func (b *BrewingStandBlockEntity) InsertIngredientOne(stack ItemStack) bool {
	if b == nil || stack.Count <= 0 || stack.IsEmpty() || !isBrewingIngredient(stack.ItemID) ||
		(!b.Ingredient.IsEmpty() && (b.Ingredient.ItemID != stack.ItemID || b.Ingredient.Count >= GetMaxStackSize(stack.ItemID))) {
		return false
	}
	if b.Ingredient.IsEmpty() {
		b.Ingredient = ItemStack{ItemID: stack.ItemID, Count: 1, Damage: stack.Damage}
	} else {
		b.Ingredient.Count++
	}
	return true
}

// InsertFuelOne adds one blaze powder's worth of brewing fuel.
func (b *BrewingStandBlockEntity) InsertFuelOne(stack ItemStack) bool {
	if b == nil || stack.ItemID != ItemBlazePowder || stack.Count <= 0 || b.Fuel >= BrewingStandFuelCapacity {
		return false
	}
	b.Fuel = min(BrewingStandFuelCapacity, b.Fuel+BrewingStandFuelCapacity)
	return true
}

// Tick advances one game tick. It consumes one fuel point when a valid brew
// starts, converts every compatible bottle together, and consumes one ingredient.
func (b *BrewingStandBlockEntity) Tick() bool {
	if b == nil {
		return false
	}
	changed := false
	if b.BrewTime <= 0 {
		_, ok := b.currentRecipe()
		if !ok || b.Fuel <= 0 {
			return false
		}
		b.Fuel--
		b.BrewTime = BrewingDurationTicks
		changed = true
	}
	b.BrewTime--
	changed = true
	if b.BrewTime != 0 {
		return changed
	}
	if _, ok := b.currentRecipe(); !ok {
		return true
	}
	brewed := false
	for index := range b.BottleSlots {
		bottle := &b.BottleSlots[index]
		if bottle.IsEmpty() {
			continue
		}
		recipe, ok := brewingRecipeForBottle(*bottle, b.Ingredient.ItemID)
		if !ok {
			continue
		}
		outputID := bottle.ItemID
		if recipe.OutputItemID != 0 {
			outputID = recipe.OutputItemID
		}
		*bottle = PotionStack(outputID, recipe.OutputPotion)
		brewed = true
	}
	if brewed {
		b.Ingredient.Count--
		if b.Ingredient.Count <= 0 {
			b.Ingredient = ItemStack{}
		}
	}
	return true
}

func (b *BrewingStandBlockEntity) currentRecipe() (BrewingRecipe, bool) {
	if b == nil || b.Ingredient.IsEmpty() {
		return BrewingRecipe{}, false
	}
	for _, bottle := range b.BottleSlots {
		if bottle.IsEmpty() {
			continue
		}
		if recipe, ok := brewingRecipeForBottle(bottle, b.Ingredient.ItemID); ok {
			return recipe, true
		}
	}
	return BrewingRecipe{}, false
}

func isBrewingIngredient(itemID int32) bool {
	if itemID == ItemRedstoneDust || itemID == ItemGlowstoneDust || itemID == ItemGunpowder || itemID == ItemDragonBreath {
		return true
	}
	if _, ok := modernPotionRecipeOutput(itemID); ok {
		return true
	}
	for _, recipe := range brewingRecipes {
		if recipe.IngredientID == itemID {
			return true
		}
	}
	return false
}

func brewingRecipeForBottle(bottle ItemStack, ingredientID int32) (BrewingRecipe, bool) {
	if ingredientID == ItemGunpowder && bottle.ItemID == ItemLingeringPotion {
		return BrewingRecipe{}, false
	}
	if ingredientID == ItemDragonBreath && bottle.ItemID != ItemSplashPotion {
		return BrewingRecipe{}, false
	}
	return BrewingRecipeFor(PotionType(bottle), ingredientID)
}

func canExtendPotion(potion string) bool {
	switch potion {
	case "minecraft:swiftness", "minecraft:slowness", "minecraft:strength", "minecraft:healing", "minecraft:harming", "minecraft:leaping", "minecraft:regeneration", "minecraft:poison", "minecraft:turtle_master", "minecraft:freezing", "minecraft:wind_charged", "minecraft:weaving", "minecraft:oozing", "minecraft:infested":
		return true
	default:
		return false
	}
}

func canStrengthenPotion(potion string) bool {
	switch potion {
	case "minecraft:swiftness", "minecraft:slowness", "minecraft:strength", "minecraft:healing", "minecraft:harming", "minecraft:leaping", "minecraft:regeneration", "minecraft:poison", "minecraft:turtle_master":
		return true
	default:
		return false
	}
}

func cloneBrewingStack(stack ItemStack) ItemStack {
	clone := stack
	clone.Components = cloneComponentRoot(stack.Components)
	return clone
}
