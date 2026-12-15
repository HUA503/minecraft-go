package inventory

import "testing"

func TestJava263WoodShelvesAreCreativeItemsWithMatchingRecipes(t *testing.T) {
	if len(woodShelfDefinitions) != 13 || LastWoodShelfItem-FirstWoodShelfItem+1 != 13 {
		t.Fatalf("shelf definitions=%d item range=%d..%d", len(woodShelfDefinitions), FirstWoodShelfItem, LastWoodShelfItem)
	}

	crafting := NewCraftingManager()
	for index, shelf := range woodShelfDefinitions {
		definition, ok := ExtendedBlockByID(shelf.itemID)
		wantName := "minecraft:" + shelf.wood + "_shelf"
		if !ok || definition.Name != wantName || definition.Category != CreativeFunctional ||
			definition.TextureItem != shelf.wood+"_shelf" || definition.DropRuntimeID != shelf.itemID || !IsPlaceableBlock(shelf.itemID) {
			t.Errorf("shelf %s definition=%+v found=%v", wantName, definition, ok)
		}
		if got, exists := ItemRegistryName(shelf.itemID); !exists || got != wantName {
			t.Errorf("shelf %d registry name=(%q,%v), want %q", shelf.itemID, got, exists, wantName)
		}
		if matches := SearchCreativeCatalog(CreativeFunctional, wantName); len(matches) != 1 || matches[0].ID != shelf.itemID {
			t.Errorf("shelf %s creative entries=%+v", wantName, matches)
		}

		var recipe *Recipe
		for i := range crafting.Recipes {
			if crafting.Recipes[i].Output.ItemID == shelf.itemID {
				recipe = &crafting.Recipes[i]
				break
			}
		}
		if recipe == nil {
			t.Errorf("shelf %s has no recipe", wantName)
			continue
		}
		if recipe.Width != 3 || recipe.Height != 3 || recipe.Output.Count != 6 || recipe.Pattern[3] != ItemAir || recipe.Pattern[4] != ItemAir || recipe.Pattern[5] != ItemAir {
			t.Errorf("shelf %s recipe=%+v", wantName, recipe)
		}
		for _, slot := range []int{0, 1, 2, 6, 7, 8} {
			if recipe.Pattern[slot] == ItemAir {
				t.Errorf("shelf %s has empty ingredient slot %d", wantName, slot)
			}
		}
		ingredient, exists := ExtendedBlockByName(shelf.ingredient)
		if !exists {
			t.Errorf("shelf %s recipe ingredient %s is not registered", wantName, shelf.ingredient)
		} else {
			grid := []int32{
				ingredient.RuntimeID, ingredient.RuntimeID, ingredient.RuntimeID,
				ItemAir, ItemAir, ItemAir,
				ingredient.RuntimeID, ingredient.RuntimeID, ingredient.RuntimeID,
			}
			result, matched := crafting.MatchCrafting(grid, 3)
			if !matched || result.ItemID != shelf.itemID || result.Count != 6 {
				t.Errorf("shelf %s craft result=(%d,%d,%v), want (%d,6,true)", wantName, result.ItemID, result.Count, matched, shelf.itemID)
			}
		}
		if index > 0 && recipe.Output.ItemID == woodShelfDefinitions[index-1].itemID {
			t.Errorf("shelf recipe %s duplicates previous output", wantName)
		}
	}
}

func TestWoodShelfFacingStatesPreserveItemAndCreateOpenRackModel(t *testing.T) {
	for _, itemID := range WoodShelfItemDefinitions() {
		for facing := 0; facing < 4; facing++ {
			for _, powered := range []bool{false, true} {
				state := WoodShelfBlockState(itemID, facing, powered)
				gotItem, gotFacing, gotPowered, ok := WoodShelfStateProperties(state)
				if !ok || gotItem != itemID || gotFacing != facing || gotPowered != powered || BlockItemForState(state) != itemID || BlockTextureForState(state) != itemID {
					t.Fatalf("shelf state %d decoded as (%d,%d,%v,%v), block item=%d texture=%d", state, gotItem, gotFacing, gotPowered, ok, BlockItemForState(state), BlockTextureForState(state))
				}
				boxes, ok := WoodShelfModelBoxes(state)
				if !ok || len(boxes) != 3 {
					t.Fatalf("shelf state %d model has %d boxes, ok=%v", state, len(boxes), ok)
				}
				back := boxes[0]
				switch facing {
				case WoodShelfFacingNorth:
					if back.MinZ != 13.0/16 || back.MaxZ != 1 {
						t.Errorf("north shelf backboard depth=[%v,%v], want [13/16,1]", back.MinZ, back.MaxZ)
					}
				case WoodShelfFacingEast:
					if back.MinX != 0 || back.MaxX != 3.0/16 {
						t.Errorf("east shelf backboard x=[%v,%v], want [0,3/16]", back.MinX, back.MaxX)
					}
				case WoodShelfFacingSouth:
					if back.MinZ != 0 || back.MaxZ != 3.0/16 {
						t.Errorf("south shelf backboard depth=[%v,%v], want [0,3/16]", back.MinZ, back.MaxZ)
					}
				case WoodShelfFacingWest:
					if back.MinX != 13.0/16 || back.MaxX != 1 {
						t.Errorf("west shelf backboard x=[%v,%v], want [13/16,1]", back.MinX, back.MaxX)
					}
				}
				for _, box := range boxes {
					if box.MinX < 0 || box.MinY < 0 || box.MinZ < 0 || box.MaxX > 1 || box.MaxY > 1 || box.MaxZ > 1 || box.MinX >= box.MaxX || box.MinY >= box.MaxY || box.MinZ >= box.MaxZ {
						t.Errorf("shelf state %d has invalid model box %+v", state, box)
					}
				}
				if collision, ok := BlockCollisionBoxes(state); !ok || len(collision) != len(boxes) {
					t.Errorf("shelf state %d collision boxes=%d, ok=%v", state, len(collision), ok)
				}
				name, properties, ok := BlockStateNBT(state)
				if !ok {
					t.Fatalf("could not encode shelf state %d", state)
				}
				restored, ok := BlockStateFromNBT(name, properties)
				if !ok || restored != state {
					t.Errorf("shelf state %d NBT round trip=(%d,%v), properties=%v", state, restored, ok, properties)
				}
			}
		}
	}
	if state := WoodShelfPlacementState(FirstWoodShelfItem, 0); state != WoodShelfStateBase+WoodShelfFacingNorth {
		t.Errorf("yaw 0 placement state=%d", state)
	}
	if state := WoodShelfPlacementState(FirstWoodShelfItem, 90); state != WoodShelfStateBase+WoodShelfFacingWest {
		t.Errorf("yaw 90 placement state=%d", state)
	}
	for _, tc := range []struct {
		yaw          float64
		facing       int
		faceX, faceZ int32
	}{{0, WoodShelfFacingNorth, 0, -1}, {90, WoodShelfFacingWest, -1, 0}, {180, WoodShelfFacingSouth, 0, 1}, {270, WoodShelfFacingEast, 1, 0}} {
		state := WoodShelfPlacementState(FirstWoodShelfItem, tc.yaw)
		faceX, faceZ, ok := WoodShelfFrontFace(state)
		if !ok || faceX != tc.faceX || faceZ != tc.faceZ {
			t.Errorf("yaw %v front=(%d,%d,%v), want (%d,%d)", tc.yaw, faceX, faceZ, ok, tc.faceX, tc.faceZ)
		}
	}
	if _, ok := BlockStateFromNBT("minecraft:oak_shelf", map[string]string{"facing": "north", "powered": "false", "waterlogged": "false"}); ok {
		t.Fatal("accepted a non-vanilla property on a shelf")
	}
	legacy, ok := BlockStateFromNBT("minecraft:oak_shelf", map[string]string{"facing": "east"})
	if !ok || legacy != WoodShelfBlockState(FirstWoodShelfItem, WoodShelfFacingEast, false) {
		t.Fatalf("legacy shelf state without powered property=(%d,%v)", legacy, ok)
	}
}
