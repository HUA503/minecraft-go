package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestRightClickChargesRespawnAnchorWithoutWindow(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.RespawnAnchorBlockState(0)) {
		t.Fatal("failed to place respawn anchor")
	}
	player := engine.AddPlayer("respawn-anchor-client-test", [16]byte{}, sim.Vec3{X: 1.5, Y: 64, Z: 1.5})
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemGlowstoneBlock, Count: 2}
	client := &Client{isLocal: true, engine: engine, player: player, hasTarget: true, targetedPos: pos}
	client.UpdateRightClick(true, 1.0/60)
	if got := engine.GetBlockIfLoaded(pos.X, pos.Y, pos.Z); got != inventory.RespawnAnchorBlockState(1) {
		t.Fatalf("right click left state=%d, want one charge", got)
	}
	if got := player.Inventory.GetSelectedItem().Count; got != 1 {
		t.Fatalf("right click left glowstone count=%d, want 1", got)
	}
	if client.placeCooldown <= 0 || !client.isSwinging {
		t.Fatalf("right click did not consume interaction: cooldown=%v swinging=%v", client.placeCooldown, client.isSwinging)
	}
}

func TestRespawnAnchorAdvancementRequiresFullCharge(t *testing.T) {
	for _, test := range []struct {
		name            string
		initialCharge   int
		wantAdvancement bool
	}{
		{name: "partial", initialCharge: inventory.RespawnAnchorMaxCharge - 2},
		{name: "full", initialCharge: inventory.RespawnAnchorMaxCharge - 1, wantAdvancement: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := sim.NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			engine.LoadGeneratedChunk(chunk.Pos, chunk)
			pos := world.BlockPos{X: 1, Y: 64, Z: 1}
			engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.RespawnAnchorBlockState(test.initialCharge))
			player := engine.AddPlayer("respawn-anchor-advancement", [16]byte{}, sim.Vec3{X: 1.5, Y: 64, Z: 1.5})
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemGlowstoneBlock, Count: 1}
			client := &Client{isLocal: true, engine: engine, player: player, hasTarget: true, targetedPos: pos, advancements: make(map[string]bool)}

			client.UpdateRightClick(true, 1.0/60)
			if got := client.advancements["minecraft:nether/charge_respawn_anchor"]; got != test.wantAdvancement {
				t.Fatalf("advancement unlocked=%t after charge %d, want %t", got, test.initialCharge+1, test.wantAdvancement)
			}
		})
	}
}
