package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalClientCanPlaceFrogspawnOnWaterSurface(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(0, 64, 2, inventory.FluidBlockState(false, 0))
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			if dx == 0 && dz == 0 {
				continue
			}
			pos := world.ChunkPos{X: dx, Z: dz}
			engine.LoadGeneratedChunk(pos, world.NewChunk(pos))
		}
	}
	player := engine.AddPlayer("frogspawn-client-test", [16]byte{1}, sim.Vec3{X: 12, Y: 64, Z: 12})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemFrogspawn, Count: 1}
	camera := render.NewCamera(.5, 66, .5)
	camera.Pitch = -30
	client := &Client{
		isLocal: true, engine: engine, player: player, camera: camera,
		hasTarget: true, targetedPos: world.BlockPos{X: 0, Y: 64, Z: 2},
	}

	if !client.PlaceBlockInFront() {
		t.Fatal("right-click placement ray did not target the water surface")
	}
	if got := engine.GetBlock(0, 65, 2); got != inventory.ItemFrogspawn {
		t.Fatalf("placed block at water surface=%d, want frogspawn", got)
	}
	if got := engine.GetBlock(0, 64, 2); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("water under frogspawn changed to %d", got)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining frogspawn stack=%d, want 0", got)
	}
}
