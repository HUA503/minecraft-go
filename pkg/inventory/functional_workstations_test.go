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
		{ItemEnchantingTable, "minecraft:enchanting_table", "enchanting_table_top"},
		{ItemBrewingStand, "minecraft:brewing_stand", "brewing_stand"},
		{ItemGrindstone, "minecraft:grindstone", "grindstone_side"},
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

func TestGrindstoneStatesAndModelBounds(t *testing.T) {
	for face := GrindstoneFaceFloor; face <= GrindstoneFaceCeiling; face++ {
		for facing := GrindstoneFacingNorth; facing <= GrindstoneFacingWest; facing++ {
			state := GrindstoneBlockState(face, facing)
			gotFace, gotFacing, ok := GrindstoneStateProperties(state)
			if !ok || gotFace != face || gotFacing != facing || BlockItemForState(state) != ItemGrindstone {
				t.Fatalf("grindstone state round trip = (%d,%d,%v), item=%d; want (%d,%d,true), item %d", gotFace, gotFacing, ok, BlockItemForState(state), face, facing, ItemGrindstone)
			}
			name, props, ok := BlockStateNBT(state)
			if !ok || name != "minecraft:grindstone" {
				t.Fatalf("grindstone NBT = %q %v %v", name, props, ok)
			}
			if restored, ok := BlockStateFromNBT(name, props); !ok || restored != state {
				t.Fatalf("grindstone NBT restored to %d,%v; want %d", restored, ok, state)
			}
			boxes, ok := GrindstoneModelBoxes(state)
			if !ok || len(boxes) != 5 {
				t.Fatalf("grindstone model boxes = %d,%v; want five", len(boxes), ok)
			}
			for _, box := range boxes {
				if box.MinX < 0 || box.MinY < 0 || box.MinZ < 0 || box.MaxX > 1 || box.MaxY > 1 || box.MaxZ > 1 || box.MinX >= box.MaxX || box.MinY >= box.MaxY || box.MinZ >= box.MaxZ {
					t.Fatalf("grindstone face=%d facing=%d has invalid model box %+v", face, facing, box)
				}
			}
		}
	}
}

func TestGrindstonePlacementUsesClickedFace(t *testing.T) {
	tests := []struct {
		name string
		face [3]int32
		want int
	}{
		{name: "floor", face: [3]int32{0, 1, 0}, want: GrindstoneFaceFloor},
		{name: "ceiling", face: [3]int32{0, -1, 0}, want: GrindstoneFaceCeiling},
		{name: "north wall", face: [3]int32{0, 0, -1}, want: GrindstoneFaceWall},
		{name: "east wall", face: [3]int32{1, 0, 0}, want: GrindstoneFaceWall},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := GrindstonePlacementState(0, test.face[0], test.face[1], test.face[2])
			face, facing, ok := GrindstoneStateProperties(state)
			if !ok || face != test.want || facing != GrindstoneFacingNorth {
				t.Fatalf("placement face=%v state=(%d,%d,%v), want face=%d facing=north", test.face, face, facing, ok, test.want)
			}
		})
	}
	if state := GrindstonePlacementState(0, 1, 1, 0); state != 0 {
		t.Fatalf("invalid placement normal produced state %d", state)
	}
}

func TestGrindstoneRecipeAcceptsDifferentWoodPlanks(t *testing.T) {
	plank := int32(0)
	for _, item := range CreativeCatalog(CreativeAll) {
		if creativeItemRegistryName(item.ID) == "minecraft:cherry_planks" {
			plank = item.ID
			break
		}
	}
	if plank == 0 {
		t.Fatal("missing cherry planks for grindstone recipe test")
	}
	grid := []int32{
		ItemStick, ItemAir, ItemStick,
		plank, ItemStoneSlab, plank,
		ItemAir, ItemAir, ItemAir,
	}
	output, matched := NewCraftingManager().MatchCrafting(grid, 3)
	if !matched || output != (ItemStack{ItemID: ItemGrindstone, Count: 1}) {
		t.Fatalf("grindstone recipe output=%+v matched=%t", output, matched)
	}
}
