package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalClientPlacesBellAgainstClickedWall(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("bell-placement-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBell, Count: 1}
	client := &Client{isLocal: true, engine: engine, player: player, camera: render.NewCamera(.5, 64.5, 0), hasTarget: true}
	if !client.PlaceBlockInFront() {
		t.Fatal("placement ray failed to place bell against stone")
	}
	state := engine.GetBlockIfLoaded(0, 64, 1)
	facing, attachment, powered, ok := inventory.BellStateProperties(state)
	if !ok || facing != inventory.BellFacingSouth || attachment != inventory.BellAttachmentSingleWall || powered {
		t.Fatalf("placed bell state=(%d,%d,%v,%v), want south-facing unpowered wall bell attached north", facing, attachment, powered, ok)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining bell stack=%d, want 0", got)
	}
}
