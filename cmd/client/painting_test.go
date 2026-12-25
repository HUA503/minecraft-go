package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalClientPlacesAndDrawsPaintingWithoutWindow(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("client-painting-test", [16]byte{}, sim.Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemPainting, Count: 1}
	client := &Client{
		isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 0), hasTarget: true,
		framebuf: render.NewFramebuffer(320, 240),
	}
	if !client.PlaceBlockInFront() {
		t.Fatal("client failed to place a painting against the targeted wall")
	}
	frames := engine.GetItemFrames()
	if len(frames) != 1 || !frames[0].Painting || frames[0].Facing != 2 {
		t.Fatalf("placed painting = %+v", frames)
	}
	if _, ok := render.GetOfficialItemImage(inventory.ItemPainting); !ok {
		t.Fatal("bundled painting icon is unavailable")
	}
	client.camera.Z = 3
	client.camera.Yaw = 180
	client.framebuf.Clear(0xFF102030)
	client.drawItemFrame(frames[0])
	changedPixels := 0
	for _, pixel := range client.framebuf.Color {
		if pixel != 0xFF102030 {
			changedPixels++
		}
	}
	if changedPixels < 10 {
		t.Fatalf("painting panel and artwork rendered only %d pixels", changedPixels)
	}
}
