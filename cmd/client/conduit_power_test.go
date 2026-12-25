package main

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestConduitPowerAddsHasteToMiningAndNightVision(t *testing.T) {
	e := sim.NewEngine()
	e.SetBlock(0, 64, 0, inventory.ItemStone)
	inventoryState := inventory.NewPlayerInventory()
	inventoryState.Slots[inventoryState.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemWoodenPickaxe, Count: 1}
	player := &sim.PlayerEntity{Inventory: inventoryState}
	client := &Client{
		player: player, engine: e, camera: render.NewCamera(.5, 64.5, -4),
		hasMiningBlock: true, miningPos: world.BlockPos{X: 0, Y: 64, Z: 0},
	}
	client.UpdateMining(true, 0.01)
	withoutConduit := client.breakProgress

	client.breakProgress = 0
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectConduitPower, DurationTicks: 40}
	player.EffectCount = 1
	client.UpdateMining(true, 0.01)
	if math.Abs(client.breakProgress-withoutConduit*1.2) > 1e-9 {
		t.Fatalf("conduit mining progress = %v, baseline %v; want +20%% haste", client.breakProgress, withoutConduit)
	}

	client.framebuf = render.NewFramebuffer(8, 8)
	for i := range client.framebuf.Color {
		client.framebuf.Color[i] = 0xFF101010
	}
	client.drawStatusEffectOverlays()
	if client.framebuf.Color[36]&0xFFFFFF < 0xD2D2D2 {
		t.Fatalf("conduit power did not apply night-vision overlay: %#08x", client.framebuf.Color[36])
	}
}
