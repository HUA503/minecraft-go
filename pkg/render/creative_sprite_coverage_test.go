package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCreativeCatalogSpriteCoverageAudit(t *testing.T) {
	missing := make([]string, 0)
	stickFallback := GetItemSprite16x16(inventory.ItemStick)
	for _, item := range inventory.CreativeCatalogView(inventory.CreativeAll) {
		sprite := GetItemSprite16x16(item.ID)
		if sprite == ([16][16]uint32{}) {
			name, _ := inventory.ItemRegistryName(item.ID)
			missing = append(missing, name+" (blank)")
			continue
		}
		if inventory.IsPlaceableBlock(item.ID) || item.ID == inventory.ItemStick {
			continue
		}
		if _, ok := GetOfficialItemSprite(item.ID); ok || sprite != stickFallback {
			continue
		}
		name, _ := inventory.ItemRegistryName(item.ID)
		missing = append(missing, name+" (generic stick fallback)")
	}
	if len(missing) > 0 {
		t.Fatalf("creative items missing visible item icons: %v", missing)
	}
}
