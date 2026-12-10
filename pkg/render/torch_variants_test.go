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
		{inventory.ItemRedstoneTorch, "redstone_torch"},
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
	if _, ok := GetOfficialTexture("block", "redstone_torch_off"); !ok || Textures[75] == nil {
		t.Fatal("unlit redstone torch state has no official block texture")
	}
	for state, wantTexture := range map[int32]int32{75: 75, 76: 76} {
		if got := inventory.BlockTextureForState(state); got != wantTexture || Textures[got] == nil {
			t.Errorf("redstone torch state %d resolves to texture %d, want loaded texture %d", state, got, wantTexture)
		}
	}
}
