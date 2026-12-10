package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCakeBlockAndItemUseBiteAwareVanillaTextures(t *testing.T) {
	inner, ok := GetOfficialTexture("block", "cake_inner")
	if !ok {
		t.Fatal("official cake inner texture is missing")
	}
	wantInner := BlockTexture(inner)
	for bites := 0; bites <= 6; bites++ {
		state := inventory.CakeBlockState(bites)
		textures := Textures[state]
		if textures == nil || textures.Top == (BlockTexture{}) || textures.Bottom == (BlockTexture{}) || textures.Side == (BlockTexture{}) {
			t.Fatalf("cake bite state %d missing one or more face textures: %+v", bites, textures)
		}
		if bites == 0 && textures.SideFaces[1] != nil {
			t.Fatalf("whole cake has a cut-face texture: %+v", textures.SideFaces[1])
		}
		if bites > 0 && (textures.SideFaces[1] == nil || *textures.SideFaces[1] != wantInner) {
			t.Fatalf("cake bite state %d inner face=%v, want texture %d", bites, textures.SideFaces[1], wantInner)
		}
	}
	icon := RenderIsometricBlock16x16(inventory.ItemCake)
	colored := 0
	for _, row := range icon {
		for _, pixel := range row {
			if pixel>>24 != 0 {
				colored++
			}
		}
	}
	if colored == 0 {
		t.Fatal("cake creative inventory icon rendered transparent")
	}
}

func TestCakeMeshKeepsInsetFacesBesideOpaqueBlocks(t *testing.T) {
	state := inventory.CakeBlockState(2)
	blocks := map[[3]int32]int32{
		{1, 1, 1}: state,
		{2, 1, 1}: 1,
		{0, 1, 1}: 1,
		{1, 2, 1}: 1,
		{1, 0, 1}: 1,
		{1, 1, 2}: 1,
		{1, 1, 0}: 1,
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 { return blocks[[3]int32{x, y, z}] }, 0, 0, 0)
	var cakeVertices []Vertex
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID == state {
			cakeVertices = append(cakeVertices, vertex)
		}
	}
	if len(cakeVertices) != 20 {
		t.Fatalf("cake emitted %d vertices beside opaque neighbors, want four inset sides and top (20)", len(cakeVertices))
	}
	for _, vertex := range cakeVertices {
		if vertex.X < 1.3125-1e-6 || vertex.X > 1.9375+1e-6 || vertex.Y < 1-1e-6 || vertex.Y > 1.875+1e-6 || vertex.Z < 1.0625-1e-6 || vertex.Z > 1.9375+1e-6 {
			t.Fatalf("cake vertex escaped bite-dependent model bounds: %+v", vertex)
		}
	}
	if IsOpaqueCube(state) {
		t.Fatal("cake was treated as a full opaque cube")
	}
}
