package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestScaffoldingUsesBundledTexturesAndOpenFrameMesh(t *testing.T) {
	definition, ok := inventory.ExtendedBlockByID(inventory.ItemScaffolding)
	if !ok {
		t.Fatal("scaffolding block definition is missing")
	}
	for _, name := range []string{definition.TextureTop, definition.TextureBottom, definition.TextureSide} {
		if _, exists := GetOfficialTexture("block", name); !exists {
			t.Errorf("bundled scaffolding block texture %q is missing", name)
		}
	}
	if _, ok := GetOfficialItemSprite(inventory.ItemScaffolding); !ok {
		t.Fatal("official scaffolding item sprite is missing")
	}
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return inventory.ScaffoldingState(0, true, false)
		}
		return inventory.ItemAir
	}, 0, 0, 0)
	if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
		t.Fatal("scaffolding produced an empty mesh")
	}
	if len(mesh.Vertices) < 36 {
		t.Fatalf("scaffolding mesh has only %d vertices; expected frame geometry", len(mesh.Vertices))
	}
}
