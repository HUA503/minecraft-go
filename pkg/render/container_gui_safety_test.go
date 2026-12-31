package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestContainerAndMultiplayerGUIsRejectInvalidFramebuffers(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	var nilFramebuffer *Framebuffer
	check := func(fb *Framebuffer) {
		fb.DrawCraftingGUI(inv, nil, inventory.ItemStack{}, false, inventory.ItemStack{}, 0, 0)
		fb.DrawFurnaceGUI(nil, inv, inventory.ItemStack{}, 0, 0)
		fb.DrawHopperGUI(nil, inv, inventory.ItemStack{}, 0, 0)
		fb.DrawContainerGUI("chest", nil, inv, inventory.ItemStack{}, 0, 0)
		fb.DrawBrewingStandGUI(nil, inv, inventory.ItemStack{}, 0, 0)
		fb.DrawCrafterGUI(nil, inv, inventory.ItemStack{}, 0, 0)
		fb.DrawDispenserGUI(nil, inv, inventory.ItemStack{}, 0, 0)
		fb.DrawMultiplayerScreen(nil, 0, "", 0, 0)
		fb.DrawServerEntryScreen("server", "", "", "", 0, 0, 0)
	}
	check(nilFramebuffer)
	for _, fb := range []*Framebuffer{
		{Width: 2, Height: 2, Color: make([]uint32, 1), Depth: make([]float32, 4)},
		{Width: 2, Height: 2, Color: make([]uint32, 4), Depth: make([]float32, 3)},
		{Width: int(^uint(0) >> 1), Height: 2},
	} {
		check(fb)
	}
}
