package inventory

import "testing"

func TestFunctionalWorkstationsArePlaceableCatalogItems(t *testing.T) {
	tests := []struct {
		id          int32
		name        string
		itemTexture string
	}{
		{ItemStonecutter, "minecraft:stonecutter", "stonecutter_top"},
		{ItemCartographyTable, "minecraft:cartography_table", "cartography_table_top"},
		{ItemFletchingTable, "minecraft:fletching_table", "fletching_table_top"},
		{ItemSmithingTable, "minecraft:smithing_table", "smithing_table_top"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			definition, ok := ExtendedBlockByName(test.name)
			if !ok || definition.RuntimeID != test.id || definition.Category != CreativeFunctional ||
				!IsPlaceableBlock(test.id) || definition.DropRuntimeID != test.id ||
				ExtendedBlockItemTextureName(test.id) != test.itemTexture {
				t.Fatalf("workstation definition = %+v, found=%v", definition, ok)
			}
			matches := SearchCreativeCatalog(CreativeFunctional, test.name)
			if len(matches) != 1 || matches[0].ID != test.id {
				t.Fatalf("functional search result = %+v, want item %d", matches, test.id)
			}
		})
	}
}
