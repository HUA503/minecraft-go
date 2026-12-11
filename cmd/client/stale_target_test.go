package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestRightClickDoesNotLoadStaleBlockTargetOnInputThread(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	chunkPos := world.ChunkPos{}
	chunk := world.NewChunk(chunkPos)
	chunk.SetBlock(1, 64, 1, inventory.ItemOakLog)
	if err := storage.SaveChunk(chunk); err != nil {
		t.Fatal(err)
	}

	engine := sim.NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	inv := inventory.NewPlayerInventory()
	inv.Slots[inv.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemCocoaBeans, Count: 1}
	client := &Client{
		engine:      engine,
		player:      &sim.PlayerEntity{Inventory: inv},
		isLocal:     true,
		hasTarget:   true,
		targetedPos: world.BlockPos{X: 1, Y: 64, Z: 1},
	}

	if _, ok := client.MineTargetedBlock(); ok {
		t.Fatal("mining succeeded for an unloaded stale target")
	}
	if client.PlaceBlockInFront() {
		t.Fatal("block placement succeeded for an unloaded stale target")
	}
	client.UpdateRightClick(true, 1.0/60)
	if engine.IsChunkLoadedInDimension(0, chunkPos) {
		t.Fatal("right-click loaded a chunk synchronously for a stale target")
	}
}
