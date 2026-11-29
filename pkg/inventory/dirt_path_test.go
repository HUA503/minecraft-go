package inventory

import "testing"

func TestDirtPathBlockShapeAndCreativeEntry(t *testing.T) {
	block, ok := ExtendedBlockByID(ItemDirtPath)
	if !ok || block.Name != "minecraft:dirt_path" || block.Category != CreativeNatural ||
		block.TextureTop != "dirt_path_top" || block.TextureSide != "dirt_path_side" ||
		block.TextureBottom != "dirt" || block.Hardness != 0.65 || block.HarvestTool != ToolShovel ||
		block.DropRuntimeID != ItemDirt {
		t.Fatalf("dirt-path definition = %+v, valid=%v", block, ok)
	}
	if !IsPlaceableBlock(ItemDirtPath) {
		t.Fatal("dirt path is not placeable")
	}
	boxes, ok := BlockCollisionBoxes(ItemDirtPath)
	if !ok || len(boxes) != 1 || boxes[0].MaxY != 15.0/16 {
		t.Fatalf("dirt-path collision boxes = %+v, valid=%v", boxes, ok)
	}
	if got := ExtendedBlockItemTextureName(ItemDirtPath); got != "dirt_path_top" {
		t.Fatalf("dirt-path item texture = %q, want dirt_path_top", got)
	}
	if got := SearchCreativeCatalog(CreativeNatural, "minecraft:dirt_path"); len(got) != 1 || got[0].ID != ItemDirtPath {
		t.Fatalf("dirt-path creative search result = %+v", got)
	}
	for _, soil := range []int32{ItemGrass, ItemDirt} {
		if !IsDirtPathSoil(soil) {
			t.Errorf("soil block %d cannot be flattened", soil)
		}
	}
	for _, blockID := range []int32{ItemStone, ItemBlueIce, ItemDirtPath} {
		if IsDirtPathSoil(blockID) {
			t.Errorf("block %d incorrectly qualifies for dirt path", blockID)
		}
	}
}
