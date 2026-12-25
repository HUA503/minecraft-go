package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestEnderChestUsesBundledOfficialModelTextureAndSprite(t *testing.T) {
	texture, ok := GetOfficialImage("entity/chest/ender.png")
	if !ok || texture.Width != 64 || texture.Height != 64 {
		t.Fatalf("ender chest texture = (%v, %dx%d), want bundled 64x64 image", ok, texture.Width, texture.Height)
	}
	sprite := GetItemSprite16x16(inventory.ItemEnderChest)
	colored := 0
	for _, row := range sprite {
		for _, pixel := range row {
			if pixel>>24 != 0 {
				colored++
			}
		}
	}
	if colored < 35 {
		t.Fatalf("ender chest sprite has only %d nontransparent pixels", colored)
	}
}
