package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestVineMergesFacesAndLosesOnlyUnsupportedAttachment(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 7, inventory.ItemStone)
	chunk.SetBlock(7, 64, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("vine", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 9.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(player.ID, pos, inventory.VineBlockState(inventory.VineFaceNorth)) {
		t.Fatal("failed to place vine on north support")
	}
	if !engine.PlaceBlock(player.ID, pos, inventory.VineBlockState(inventory.VineFaceWest)) {
		t.Fatal("failed to merge west vine attachment")
	}
	faces, ok := inventory.VineStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || faces != inventory.VineFaceNorth|inventory.VineFaceWest {
		t.Fatalf("merged vine faces=%05b valid=%v", faces, ok)
	}
	engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 8, Y: 64, Z: 7}, inventory.ItemAir)
	faces, ok = inventory.VineStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z))
	if !ok || faces != inventory.VineFaceWest {
		t.Fatalf("vine after losing north support=%05b valid=%v", faces, ok)
	}
	engine.BreakBlockWithTool(player.ID, world.BlockPos{X: 7, Y: 64, Z: 8}, inventory.ItemAir)
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("unsupported vine remained: %d", got)
	}
}

func TestVineRequiresSupportAndShearsHarvestIt(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 7, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("vine", [16]byte{2}, Vec3{X: 8.5, Y: 64, Z: 9.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if engine.PlaceBlock(player.ID, pos, inventory.VineBlockState(inventory.VineFaceSouth)) {
		t.Fatal("vine attached without a supporting block")
	}
	if !engine.PlaceBlock(player.ID, pos, inventory.VineBlockState(inventory.VineFaceNorth)) {
		t.Fatal("failed to place supported vine")
	}
	if drop, _ := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemShears); drop != inventory.ItemVines {
		t.Fatalf("shears break returned item=%d, want vines", drop)
	}
	vineDrops := 0
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemVines {
			vineDrops += drop.Count
		}
	}
	if vineDrops != 1 {
		t.Fatalf("shears yielded %d vines, want one", vineDrops)
	}
}
