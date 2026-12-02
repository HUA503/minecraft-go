package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalClientCanPlaceAndDrawItemFrameWithoutWindow(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("client-frame-test", [16]byte{}, sim.Vec3{X: 10, Y: 64, Z: 10})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFrame, Count: 1}
	client := &Client{
		isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 0), hasTarget: true,
		framebuf: render.NewFramebuffer(320, 240),
	}
	if !client.PlaceBlockInFront() {
		t.Fatal("client failed to place a frame against the targeted block")
	}
	frames := engine.GetItemFrames()
	if len(frames) != 1 || frames[0].Position != (world.BlockPos{X: 0, Y: 64, Z: 1}) || frames[0].Facing != 2 {
		t.Fatalf("placed frames = %+v", frames)
	}
	if !engine.SetItemFrameItem(frames[0].Position, frames[0].Facing, inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}) {
		t.Fatal("could not put a diamond icon in the test frame")
	}
	frames = engine.GetItemFrames()
	client.camera.Z = 3
	client.camera.Yaw = 180
	if _, ok := render.GetOfficialImage("block/item_frame"); !ok {
		t.Fatal("bundled item-frame texture is unavailable")
	}
	if _, ok := render.GetOfficialItemSprite(inventory.ItemDiamond); !ok {
		t.Fatal("bundled diamond item sprite is unavailable")
	}
	client.framebuf.Clear(0xFF102030)
	client.drawItemFrame(frames[0])
	changedPixels := 0
	for _, pixel := range client.framebuf.Color {
		if pixel != 0xFF102030 {
			changedPixels++
		}
	}
	if changedPixels < 10 {
		t.Fatalf("textured frame and item rendered only %d pixels", changedPixels)
	}
}

func TestItemFrameFacingNormalMapping(t *testing.T) {
	for index, normal := range [][3]int32{{0, 0, 1}, {-1, 0, 0}, {0, 0, -1}, {1, 0, 0}, {0, 1, 0}, {0, -1, 0}} {
		facing, ok := sim.ItemFrameFacingFromNormal(normal[0], normal[1], normal[2])
		if !ok || int(facing) != index {
			t.Errorf("normal %v maps to (%d,%t), want facing %d", normal, facing, ok, index)
		}
	}
	if _, ok := sim.ItemFrameFacingFromNormal(1, 1, 0); ok {
		t.Fatal("non-unit face normal was accepted")
	}
}
