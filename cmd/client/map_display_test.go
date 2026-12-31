package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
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

func TestHeldFilledMapRefreshesAutomaticallyAtInterval(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.ItemGrass)
	engine.World[world.ChunkPos{}] = chunk
	player := engine.AddPlayer("map explorer", [16]byte{}, sim.Vec3{X: 8, Y: 65, Z: 8})
	data, err := engine.CreateMap(8, 8, 0)
	if err != nil {
		t.Fatal(err)
	}
	stack, _ := inventory.FilledMapStack(data.ID)
	player.Inventory.Slots[0] = stack
	client := &Client{engine: engine, player: player, isLocal: true}
	client.UpdateRightClick(false, 0)
	first, _, err := engine.MapSnapshot(data.ID)
	if err != nil || first.Colors[64*128+64] != 5 {
		t.Fatalf("initial held-map refresh = %d err=%v", first.Colors[64*128+64], err)
	}
	chunk.SetBlock(8, 64, 8, 9)
	client.UpdateRightClick(false, .025)
	unchanged, _, _ := engine.MapSnapshot(data.ID)
	if unchanged.Colors[64*128+64] != 5 {
		t.Fatal("map refreshed before its interval elapsed")
	}
	engine.TickCount = 16 // the refresh advances through the full 16-column map stripe cycle
	client.UpdateRightClick(false, .025)
	updated, _, _ := engine.MapSnapshot(data.ID)
	if updated.Colors[64*128+64] != 50 {
		t.Fatalf("map did not refresh after interval: color=%d", updated.Colors[64*128+64])
	}
}

func TestEmptyMapUseCreatesFilledMapWithoutLosingItems(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("map maker", [16]byte{}, sim.Vec3{X: 8, Y: 65, Z: 8})
	client := &Client{engine: engine, player: player}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMap, Count: 1}
	if !client.useEmptyMap() {
		t.Fatal("single empty map use failed")
	}
	filledID, ok := inventory.FilledMapID(player.Inventory.Slots[0])
	if !ok {
		t.Fatalf("selected stack did not become filled map: %#v", player.Inventory.Slots[0])
	}
	if data, exists, err := engine.MapSnapshot(filledID); err != nil || !exists || data.CenterX != 0 || data.CenterZ != 0 {
		t.Fatalf("created map = %+v exists=%v err=%v", data, exists, err)
	}

	player.Inventory.Slots[1] = inventory.ItemStack{ItemID: inventory.ItemMap, Count: 2}
	player.Inventory.SelectedHotbar = 1
	if !client.useEmptyMap() {
		t.Fatal("stacked empty map use failed")
	}
	if player.Inventory.Slots[1].ItemID != inventory.ItemMap || player.Inventory.Slots[1].Count != 1 {
		t.Fatalf("empty map stack after use = %#v", player.Inventory.Slots[1])
	}
}

func TestEmptyMapUseRefusesFullInventoryStackOverflow(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("full map maker", [16]byte{}, sim.Vec3{})
	client := &Client{engine: engine, player: player}
	for slot := range player.Inventory.Slots {
		player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemMap, Count: 2}
	if client.useEmptyMap() {
		t.Fatal("used map despite having no room for the filled map")
	}
	if player.Inventory.Slots[0].Count != 2 {
		t.Fatal("empty map was consumed with a full inventory")
	}
}
