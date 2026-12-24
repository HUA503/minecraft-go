package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalClientPlacesDispenserWithViewFacing(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 0, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	loadClientTestChunkNeighborhood(engine)
	player := engine.AddPlayer("dispenser-placement-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDispenser, Count: 1}
	camera := render.NewCamera(.5, 66, .5)
	camera.Pitch = -70
	client := &Client{isLocal: true, engine: engine, player: player, camera: camera, hasTarget: true}
	if !client.PlaceBlockInFront() {
		t.Fatal("client failed to place dispenser against support block")
	}
	state := engine.GetBlockIfLoaded(0, 65, 0)
	facing, triggered, ok := inventory.DispenserStateProperties(state)
	if !ok || facing != inventory.PistonFacingDown || triggered {
		t.Fatalf("dispenser placement state=(%d,%t,%t), want facing down and untriggered", facing, triggered, ok)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining dispenser count=%d, want 0", got)
	}
}
