package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestTorchVariantsUseOfficialTexturesAndCrossedMesh(t *testing.T) {
	for _, item := range []struct {
		id      int32
		texture string
	}{
		{inventory.ItemSoulTorch, "soul_torch"},
		{inventory.ItemCopperTorch, "copper_torch"},
	} {
		if !IsFoliage(item.id) || IsOpaqueCube(item.id) {
			t.Errorf("torch %d is not rendered as a crossed cutout", item.id)
		}
		if _, ok := GetOfficialTexture("block", item.texture); !ok {
			t.Errorf("official torch texture %q is unavailable", item.texture)
		}
		if _, ok := GetOfficialItemSprite(item.id); !ok {
			t.Errorf("official torch inventory sprite %q is unavailable", item.texture)
		}
	}
}
