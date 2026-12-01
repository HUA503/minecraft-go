package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestSporeBlossomUsesOfficialTexturesAndHangingMesh(t *testing.T) {
	if got := GetOfficialItemTextureName(inventory.ItemSporeBlossom); got != "spore_blossom" {
		t.Fatalf("spore blossom item texture = %q, want spore_blossom", got)
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemSporeBlossom); !ok {
		t.Fatal("official spore blossom item sprite is missing")
	}
	if Textures[inventory.ItemSporeBlossom] == nil || Textures[inventory.SporeBlossomStemTextureID] == nil {
		t.Fatal("spore blossom petals or stem texture was not loaded")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return inventory.ItemSporeBlossom
		}
		return 0
	}, 0, 0, 0)
	if len(mesh.Vertices) != 16 || len(mesh.Indices) != 48 {
		t.Fatalf("spore blossom mesh has %d vertices/%d indices, want 16/48", len(mesh.Vertices), len(mesh.Indices))
	}
	minY, maxY := mesh.Vertices[0].Y, mesh.Vertices[0].Y
	for index, vertex := range mesh.Vertices {
		wantTexture := inventory.ItemSporeBlossom
		if index >= 8 {
			wantTexture = inventory.SporeBlossomStemTextureID
		}
		if vertex.BlockID != wantTexture {
			t.Errorf("vertex %d texture ID = %d, want %d", index, vertex.BlockID, wantTexture)
		}
		if index < 8 && (vertex.NormalY != -1 || vertex.FaceIndex != 3) {
			t.Errorf("petal vertex %d is not on a horizontal, downward-visible face: %+v", index, vertex)
		}
		if index < 8 && vertex.Y > 0.28 {
			t.Errorf("petal vertex %d is too high in the hanging bloom: y=%.2f", index, vertex.Y)
		}
		if vertex.Y < minY {
			minY = vertex.Y
		}
		if vertex.Y > maxY {
			maxY = vertex.Y
		}
	}
	if minY < 0.19 || maxY > 1.01 || maxY < 0.99 {
		t.Fatalf("hanging blossom mesh vertical bounds = %.2f..%.2f, want petals below ceiling and stem reaching ceiling", minY, maxY)
	}
}
