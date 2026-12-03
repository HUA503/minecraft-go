package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestNetherVineTexturesAndCrossedPlantMesh(t *testing.T) {
	for _, tc := range []struct {
		item, head, plant int32
		plantTexture      int32
		textureName       string
	}{
		{inventory.ItemWeepingVines, inventory.WeepingVineHead, inventory.WeepingVinePlant, inventory.WeepingVinesPlantTextureID, "weeping_vines"},
		{inventory.ItemTwistingVines, inventory.TwistingVineHead, inventory.TwistingVinePlant, inventory.TwistingVinesPlantTextureID, "twisting_vines"},
	} {
		if name := GetOfficialItemTextureName(tc.item); name != tc.textureName {
			t.Errorf("item %d texture=%q, want %q", tc.item, name, tc.textureName)
		}
		if Textures[tc.item] == nil || Textures[tc.plantTexture] == nil {
			t.Fatalf("missing official textures for %s head/body", tc.textureName)
		}
		mesh := &Mesh{}
		addCrossedQuads(mesh, 1, 2, 3, inventory.BlockTextureForState(tc.plant))
		if len(mesh.Vertices) != 8 || len(mesh.Indices) != 24 {
			t.Fatalf("%s plant mesh vertices=%d indices=%d", tc.textureName, len(mesh.Vertices), len(mesh.Indices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != tc.plantTexture {
				t.Fatalf("%s plant vertex uses texture %d", tc.textureName, vertex.BlockID)
			}
		}
	}
}
