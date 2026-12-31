package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSpecializedGUIsRejectInvalidFramebuffers(t *testing.T) {
	inv := inventory.NewPlayerInventory()
	check := func(fb *Framebuffer) {
		fb.DrawCartographyGUI(inv, [2]inventory.ItemStack{}, inventory.ItemStack{}, inventory.ItemStack{}, 0, 0)
		fb.DrawGrindstoneGUI(inv, [2]inventory.ItemStack{}, inventory.ItemStack{}, inventory.ItemStack{}, 0, 0)
		fb.DrawLoomGUI(inv, [3]inventory.ItemStack{}, inventory.ItemStack{}, "", inventory.ItemStack{}, 0, 0)
		fb.DrawLecternBookGUI([]string{"page"}, 0, 0, 0)
		fb.DrawSignEditor([4]string{}, 0, false)
		fb.DrawInventoryStatusEffects([]world.PlayerStatusEffect{{ID: "minecraft:speed", DurationTicks: 200}}, 0, 0, 200, 1)
		fb.DrawStatusEffectsHUD([]world.PlayerStatusEffect{{ID: "minecraft:speed", DurationTicks: 200}})
		fb.DrawCreativeInventoryGUIWithEffects(inv, inventory.ItemStack{}, inventory.CreativeBlocks, "", 0, 0, 0, 0, 0, false, inventory.CreativeHotbarPresets{}, nil)
		fb.DrawCraftingGUIWithEffects(inv, nil, inventory.ItemStack{}, false, inventory.ItemStack{}, 0, 0, nil)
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
