package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalClientPlacesArmorStandOnBlockTopWithoutWindow(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("client-armor-stand-test", [16]byte{}, sim.Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemArmorStand, Count: 2}
	client := &Client{
		isLocal: true, isCreative: false, engine: engine, player: player,
		camera: render.NewCamera(.5, 65.4, .5), hasTarget: true,
		targetedPos: world.BlockPos{X: 0, Y: 64, Z: 2}, framebuf: render.NewFramebuffer(320, 240),
	}
	client.camera.Pitch = -12
	if !client.PlaceBlockInFront() {
		t.Fatal("client failed to place armor stand on the targeted block")
	}
	stands := 0
	for _, mob := range engine.GetMobs() {
		if mob.Type == sim.MobArmorStand {
			stands++
			if mob.Position != (sim.Vec3{X: .5, Y: 65, Z: 2.5}) {
				t.Errorf("armor stand position = %+v", mob.Position)
			}
		}
	}
	if stands != 1 {
		t.Fatalf("armor stands placed = %d, want 1", stands)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("remaining armor stand count = %d, want 1", got)
	}
	client.camera.X, client.camera.Y, client.camera.Z = .5, 66, 0
	client.framebuf.Clear(0xFF102030)
	mobs := engine.GetMobs()
	client.drawMob(&mobs[0])
	changedPixels := 0
	for _, pixel := range client.framebuf.Color {
		if pixel != 0xFF102030 {
			changedPixels++
		}
	}
	if changedPixels < 10 {
		t.Fatalf("armor stand renderer changed only %d pixels", changedPixels)
	}
}
