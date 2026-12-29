package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestHeldFilledMapDrawsSavedMapRaster(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("map viewer", [16]byte{}, sim.Vec3{X: 1, Y: 64, Z: 1})
	data, err := engine.CreateMapForPlayer(player.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	colors := make([]byte, 128*128)
	colors[1] = 6 // grass at full brightness
	if err := engine.UpdateMapColors(data.ID, colors); err != nil {
		t.Fatal(err)
	}
	stack, ok := inventory.FilledMapStack(data.ID)
	if !ok {
		t.Fatal("create filled map stack")
	}
	player.Inventory.Slots[0] = stack
	client := &Client{engine: engine, player: player, framebuf: render.NewFramebuffer(640, 480), equipProgress: 1}
	client.drawHeldItem()

	mapX := client.framebuf.Width - 150 + 8 - 105
	mapY := client.framebuf.Height - 165 - 145
	if got := client.framebuf.Color[mapY*client.framebuf.Width+mapX]; got != 0xFFB99B61 {
		t.Fatalf("unexplored parchment pixel = %#08X", got)
	}
	if got := client.framebuf.Color[mapY*client.framebuf.Width+mapX+2]; got != 0xFF7FB238 {
		t.Fatalf("filled map pixel = %#08X, want grass", got)
	}
}
