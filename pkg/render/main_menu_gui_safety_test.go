package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestMainMenuAndInventoryScreensRejectInvalidFramebuffers(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	check := func(fb *Framebuffer) {
		fb.DrawTitleScreenWithActions(0, 0)
		fb.DrawOptionsScreen(0, 0, 0)
		fb.DrawAdvancementScreen(nil, 0)
		fb.DrawWorldSelectScreenWithLoading(nil, -1, true, 0, 0)
		fb.DrawNewWorldScreen("world", 0, "", 0, 0, 0)
		fb.DrawInventoryGUI(inv)
	}
	var nilFramebuffer *Framebuffer
	check(nilFramebuffer)
	for _, fb := range []*Framebuffer{
		{Width: 2, Height: 2, Color: make([]uint32, 1), Depth: make([]float32, 4)},
		{Width: 2, Height: 2, Color: make([]uint32, 4), Depth: make([]float32, 3)},
		{Width: int(^uint(0) >> 1), Height: 2},
	} {
		check(fb)
	}
}
