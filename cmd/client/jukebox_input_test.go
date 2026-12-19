package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestRightClickInsertsAndEjectsJukeboxRecord(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemJukebox)
	player := engine.AddPlayer("jukebox-input-test", [16]byte{1}, sim.Vec3{X: 1.5, Y: 65, Z: 1.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMusicDiscFlurry, Count: 1}
	client := &Client{
		isLocal: true, engine: engine, player: player,
		camera: render.NewCamera(1.5, 65, 1.5), hasTarget: true, targetedPos: pos,
	}
	client.UpdateRightClick(true, 1.0/60)
	if !player.Inventory.Slots[0].IsEmpty() || client.placeCooldown <= 0 {
		t.Fatalf("jukebox insert left stack=%+v cooldown=%v", player.Inventory.Slots[0], client.placeCooldown)
	}
	client.placeCooldown = 0
	client.UpdateRightClick(true, 1.0/60)
	if drops := engine.GetItemDrops(); len(drops) != 1 || drops[0].ItemID != inventory.ItemMusicDiscFlurry {
		t.Fatalf("jukebox eject drops = %+v, want one Flurry disc", drops)
	}
}
