package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestNetherWartUsesOfficialStageTextures(t *testing.T) {
	for age := 0; age <= inventory.CropMaxAge(inventory.CropNetherWart); age++ {
		state := inventory.CropBlockState(inventory.CropNetherWart, age)
		if Textures[state] == nil || !IsFoliage(state) {
			t.Fatalf("nether wart age %d has no cutout texture", age)
		}
	}
	for _, stage := range []string{"nether_wart_stage0", "nether_wart_stage1", "nether_wart_stage2"} {
		if _, ok := GetOfficialTexture("block", stage); !ok {
			t.Errorf("official texture %s is missing", stage)
		}
	}
}
