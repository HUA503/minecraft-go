package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestCreativeInventoryGUIRejectsInvalidFramebuffers(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	var nilFramebuffer *Framebuffer
	nilFramebuffer.DrawCreativeInventoryGUIWithSearchState(inv, inventory.ItemStack{}, inventory.CreativeBlocks, "", 0, 0, 0, 0, 0, false)

	for _, fb := range []*Framebuffer{
		{Width: 2, Height: 2, Color: make([]uint32, 1), Depth: make([]float32, 4)},
		{Width: 2, Height: 2, Color: make([]uint32, 4), Depth: make([]float32, 3)},
		{Width: int(^uint(0) >> 1), Height: 2},
	} {
		fb.DrawCreativeInventoryGUIWithSearchState(inv, inventory.ItemStack{}, inventory.CreativeBlocks, "", 0, 0, 0, 0, 0, false)
	}
}
