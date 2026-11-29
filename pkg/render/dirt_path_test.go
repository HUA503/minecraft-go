package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestDirtPathUsesVanillaTexturesAndSixteenthLowerMesh(t *testing.T) {
	definition, ok := inventory.ExtendedBlockByID(inventory.ItemDirtPath)
	if !ok {
		t.Fatal("dirt-path block definition is missing")
	}
	for _, face := range []struct {
		label   string
		texture string
	}{
		{"top", definition.TextureTop}, {"side", definition.TextureSide}, {"bottom", definition.TextureBottom},
	} {
		if _, ok := GetOfficialTexture("block", face.texture); !ok {
			t.Errorf("missing vanilla %s texture %q", face.label, face.texture)
		}
	}

	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 3 && y == 4 && z == 5 {
			return inventory.ItemDirtPath
		}
		return 0
	}, 0, 0, 0)
	if len(mesh.Vertices) != 24 || len(mesh.Indices) != 36 {
		t.Fatalf("isolated dirt-path mesh = %d vertices/%d indices, want 24/36", len(mesh.Vertices), len(mesh.Indices))
	}
	maxY := float32(0)
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != inventory.ItemDirtPath {
			t.Fatalf("mesh vertex texture block = %d, want dirt path %d", vertex.BlockID, inventory.ItemDirtPath)
		}
		maxY = max(maxY, vertex.Y)
	}
	if maxY != 4+15.0/16 {
		t.Fatalf("dirt-path mesh top = %f, want %f", maxY, 4+15.0/16)
	}

	engine := sim.NewEngine()
	engine.SetBlock(3, 4, 5, inventory.ItemDirtPath)
	texture := Textures[inventory.ItemDirtPath]
	if texture == nil {
		t.Fatal("dirt-path face textures were not loaded")
	}
	for _, face := range []struct {
		label string
		got   *BlockTexture
		name  string
	}{
		{"top", &texture.Top, definition.TextureTop},
		{"bottom", &texture.Bottom, definition.TextureBottom},
		{"side", &texture.Side, definition.TextureSide},
	} {
		want, ok := GetOfficialTexture("block", face.name)
		if !ok || *face.got != want {
			t.Errorf("loaded %s face texture does not match official %q", face.label, face.name)
		}
	}
}
