package inventory

import "testing"

func TestVineCatalogAndAttachmentStateNBT(t *testing.T) {
	items := SearchCreativeCatalog(CreativeNatural, "minecraft:vine")
	if len(items) != 1 || items[0].ID != ItemVines || !IsPlaceableBlock(ItemVines) {
		t.Fatalf("vine catalog entry=%+v placeable=%v", items, IsPlaceableBlock(ItemVines))
	}
	for faces := uint8(1); faces <= 0x1f; faces++ {
		state := VineBlockState(faces)
		gotFaces, ok := VineStateProperties(state)
		if !ok || gotFaces != faces {
			t.Fatalf("faces=%05b state properties=(%05b,%v)", faces, gotFaces, ok)
		}
		boxes, ok := VineModelBoxes(state)
		if !ok || len(boxes) == 0 {
			t.Fatalf("faces=%05b model boxes=%+v ok=%v", faces, boxes, ok)
		}
		name, properties, ok := BlockStateNBT(state)
		if !ok || name != "minecraft:vine" {
			t.Fatalf("faces=%05b NBT=(%s,%v,%v)", faces, name, properties, ok)
		}
		if decoded, ok := BlockStateFromNBT(name, properties); !ok || decoded != state {
			t.Fatalf("faces=%05b decoded=(%d,%v), want %d", faces, decoded, ok, state)
		}
	}
}

func TestVinePlacementFaceUsesAttachedSupportDirection(t *testing.T) {
	cases := []struct {
		x, y, z int32
		want    uint8
	}{{0, 0, 1, VineFaceNorth}, {0, 0, -1, VineFaceSouth}, {1, 0, 0, VineFaceWest}, {-1, 0, 0, VineFaceEast}, {0, -1, 0, VineFaceUp}}
	for _, tc := range cases {
		got, ok := VinePlacementFace(tc.x, tc.y, tc.z)
		if !ok || got != tc.want {
			t.Errorf("face=(%d,%d,%d) maps to (%05b,%v), want %05b", tc.x, tc.y, tc.z, got, ok, tc.want)
		}
	}
}

func TestVinesAreClimbableButOtherAttachedBlocksAreNot(t *testing.T) {
	if !IsClimbableBlock(65) || !IsClimbableBlock(VineBlockState(VineFaceNorth|VineFaceUp)) {
		t.Fatal("ladder or vine state is not climbable")
	}
	if IsClimbableBlock(ItemStone) || IsClimbableBlock(GlowLichenBlockState(LichenFaceNorth, false)) {
		t.Fatal("solid block or glow lichen was classified as climbable")
	}
}
