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

func TestGroundPetalPlantsUseOfficialTexturesAndThinTopMeshes(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemPinkPetals, inventory.ItemWildflowers} {
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("official item sprite for ground petal plant %d is missing", itemID)
		}
		if Textures[itemID] == nil || Textures[inventory.GroundPetalStemTextureID(itemID)] == nil {
			t.Errorf("petal or stem texture for ground plant %d was not loaded", itemID)
		}
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return itemID
			}
			return 0
		}, 0, 0, 0)
		if len(mesh.Vertices) != 12 || len(mesh.Indices) != 30 {
			t.Errorf("ground petal mesh %d has %d vertices/%d indices, want 12/30", itemID, len(mesh.Vertices), len(mesh.Indices))
			continue
		}
		for i := 0; i < 4; i++ {
			if mesh.Vertices[i].BlockID != itemID || mesh.Vertices[i].FaceIndex != 2 || mesh.Vertices[i].NormalY != 1 || mesh.Vertices[i].Y != 0.075 {
				t.Errorf("ground petal top vertex %d for %d has wrong texture/orientation/height: %+v", i, itemID, mesh.Vertices[i])
			}
		}
		for i := 4; i < len(mesh.Vertices); i++ {
			if mesh.Vertices[i].BlockID != inventory.GroundPetalStemTextureID(itemID) || mesh.Vertices[i].Y < 0 || mesh.Vertices[i].Y > 0.14 {
				t.Errorf("ground petal stem vertex %d for %d is invalid: %+v", i, itemID, mesh.Vertices[i])
			}
		}
	}
}

func TestLeafLitterAndPaleHangingMossTexturesAndMeshes(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemLeafLitter, inventory.ItemPaleHangingMoss, inventory.ItemHangingRoots} {
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("official item sprite for natural plant %d is missing", itemID)
		}
		if Textures[itemID] == nil {
			t.Errorf("block texture for natural plant %d was not loaded", itemID)
		}
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return itemID
			}
			return 0
		}, 0, 0, 0)
		if itemID == inventory.ItemLeafLitter {
			if len(mesh.Vertices) != 4 || len(mesh.Indices) != 6 || mesh.Vertices[0].FaceIndex != 2 || mesh.Vertices[0].Y != 0.0625 {
				t.Errorf("leaf litter mesh has wrong thin top layer geometry: %+v", mesh)
			}
		} else if itemID == inventory.ItemPaleHangingMoss && (len(mesh.Vertices) != 8 || len(mesh.Indices) != 24 || mesh.Vertices[0].Y < 0.149 || mesh.Vertices[0].Y > 0.151 || mesh.Vertices[1].Y != 1) {
			t.Errorf("pale hanging moss mesh has wrong hanging geometry: %+v", mesh)
		} else if itemID == inventory.ItemHangingRoots && (len(mesh.Vertices) != 8 || len(mesh.Indices) != 24 || mesh.Vertices[0].Y < 0.179 || mesh.Vertices[0].Y > 0.181 || mesh.Vertices[1].Y != 1) {
			t.Errorf("hanging roots mesh has wrong underside geometry: %+v", mesh)
		}
	}
}

func TestCoralPlantAndFanTexturesAndMeshes(t *testing.T) {
	for itemID := inventory.FirstLiveCoralPlant; itemID < inventory.FirstDeadCoralFan+5; itemID++ {
		if _, ok := GetOfficialItemSprite(itemID); !ok {
			t.Errorf("coral item sprite %d is missing", itemID)
		}
		if Textures[itemID] == nil {
			t.Errorf("coral block texture %d is missing", itemID)
		}
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return itemID
			}
			return 0
		}, 0, 0, 0)
		if inventory.IsCoralPlantBlock(itemID) {
			if len(mesh.Vertices) != 8 || len(mesh.Indices) != 24 || mesh.Vertices[1].Y != 0.78 {
				t.Errorf("coral plant %d has wrong branch mesh: %+v", itemID, mesh)
			}
		} else if len(mesh.Vertices) != 4 || len(mesh.Indices) != 6 || mesh.Vertices[0].FaceIndex != 2 || mesh.Vertices[0].Y != 0.1 {
			t.Errorf("coral fan %d has wrong floor fan mesh: %+v", itemID, mesh)
		}
	}
}
