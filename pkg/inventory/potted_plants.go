package inventory

// Potted plant states have independent Java registry IDs. These project-local
// IDs deliberately live outside the item catalog: potted variants are blocks,
// not creative inventory entries.
const FirstPottedPlantState int32 = 58000

type pottedPlantDefinition struct {
	item int32
	name string
}

var pottedPlantDefinitions = []pottedPlantDefinition{
	{6, "oak_sapling"},
	{10063, "poplar_sapling"},
	{FirstAdditionalSapling, "spruce_sapling"}, {FirstAdditionalSapling + 1, "birch_sapling"},
	{FirstAdditionalSapling + 2, "jungle_sapling"}, {FirstAdditionalSapling + 3, "acacia_sapling"},
	{FirstAdditionalSapling + 4, "dark_oak_sapling"}, {FirstAdditionalSapling + 5, "mangrove_propagule"},
	{FirstAdditionalSapling + 6, "cherry_sapling"}, {FirstAdditionalSapling + 7, "pale_oak_sapling"},
	{FirstAdditionalSapling + 8, "azalea_bush"}, {FirstAdditionalSapling + 9, "flowering_azalea_bush"},
	{FirstSmallFlower, "blue_orchid"}, {FirstSmallFlower + 1, "allium"},
	{FirstSmallFlower + 2, "azure_bluet"}, {FirstSmallFlower + 3, "red_tulip"},
	{FirstSmallFlower + 4, "orange_tulip"}, {FirstSmallFlower + 5, "white_tulip"},
	{FirstSmallFlower + 6, "pink_tulip"}, {FirstSmallFlower + 7, "oxeye_daisy"},
	{FirstSmallFlower + 8, "cornflower"}, {FirstSmallFlower + 9, "lily_of_the_valley"},
	{ItemDandelion, "dandelion"}, {ItemPoppy, "poppy"}, {ItemWitherRose, "wither_rose"},
	{ItemGoldenDandelion, "golden_dandelion"},
	{ItemTorchflower, "torchflower"}, {ItemClosedEyeblossom, "closed_eyeblossom"}, {ItemOpenEyeblossom, "open_eyeblossom"},
	{ItemBrownMushroom, "brown_mushroom"}, {ItemRedMushroom, "red_mushroom"},
	{ItemCrimsonFungus, "crimson_fungus"}, {ItemWarpedFungus, "warped_fungus"},
	{ItemCrimsonRoots, "crimson_roots"}, {ItemWarpedRoots, "warped_roots"},
	{33, "fern"}, {32, "dead_bush"}, {81, "cactus"},
	{ItemBamboo, "bamboo"},
}

func PottedPlantBlockState(item int32) (int32, bool) {
	for i, definition := range pottedPlantDefinitions {
		if definition.item == item {
			return FirstPottedPlantState + int32(i), true
		}
	}
	return 0, false
}

func PottedPlantItem(state int32) (int32, bool) {
	index := state - FirstPottedPlantState
	if index < 0 || int(index) >= len(pottedPlantDefinitions) {
		return 0, false
	}
	return pottedPlantDefinitions[index].item, true
}

func PottedPlantRegistryName(state int32) (string, bool) {
	index := state - FirstPottedPlantState
	if index < 0 || int(index) >= len(pottedPlantDefinitions) {
		return "", false
	}
	return "minecraft:potted_" + pottedPlantDefinitions[index].name, true
}

func PottedPlantStateFromRegistryName(name string) (int32, bool) {
	for i, definition := range pottedPlantDefinitions {
		if name == "minecraft:potted_"+definition.name {
			return FirstPottedPlantState + int32(i), true
		}
	}
	return 0, false
}

func IsPottedPlantBlock(state int32) bool {
	_, ok := PottedPlantItem(state)
	return ok
}
