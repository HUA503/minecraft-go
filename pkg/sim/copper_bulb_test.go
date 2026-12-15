package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestCopperBulbTogglesLitOnPoweredRisingEdge(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadChunk(world.ChunkPos{}, chunk)
	leverPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	bulbPos := world.BlockPos{X: 9, Y: 64, Z: 8}
	itemID := inventory.FirstCopperBulbItem + 2
	engine.SetBlock(leverPos.X, leverPos.Y, leverPos.Z, inventory.LeverBlockState(inventory.LeverFaceFloor, 0, false))
	if !engine.PlaceBlock(0, bulbPos, itemID) {
		t.Fatal("failed to place oxidized copper bulb")
	}
	assert := func(lit, powered bool) {
		t.Helper()
		gotItem, gotLit, gotPowered, ok := inventory.CopperBulbStateProperties(engine.GetBlock(bulbPos.X, bulbPos.Y, bulbPos.Z))
		if !ok || gotItem != itemID || gotLit != lit || gotPowered != powered {
			t.Fatalf("copper bulb state=(%d,%t,%t,%t), want (%d,%t,%t)", gotItem, gotLit, gotPowered, ok, itemID, lit, powered)
		}
	}
	assert(false, false)
	if !engine.ToggleLever(leverPos) {
		t.Fatal("failed to power lever")
	}
	assert(true, true)
	if !engine.ToggleLever(leverPos) {
		t.Fatal("failed to unpower lever")
	}
	assert(true, false)
	if !engine.ToggleLever(leverPos) {
		t.Fatal("failed to repower lever")
	}
	assert(false, true)
}

func TestCopperBulbRespondsToPoweredWireAndConnectsInRedstone(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(9, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	leverPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	wirePos := world.BlockPos{X: 9, Y: 64, Z: 8}
	bulbPos := world.BlockPos{X: 10, Y: 64, Z: 8}
	engine.SetBlock(leverPos.X, leverPos.Y, leverPos.Z, inventory.LeverBlockState(inventory.LeverFaceFloor, 0, false))
	if !engine.PlaceBlock(0, wirePos, inventory.ItemRedstoneDust) || !engine.PlaceBlock(0, bulbPos, inventory.FirstCopperBulbItem) {
		t.Fatal("failed to place wire or copper bulb")
	}
	if !redstoneConnectsTo(engine.GetBlock(bulbPos.X, bulbPos.Y, bulbPos.Z)) {
		t.Fatal("copper bulb did not join redstone wire topology")
	}
	if !engine.ToggleLever(leverPos) {
		t.Fatal("failed to power lever")
	}
	for range 4 {
		engine.Tick()
	}
	_, lit, powered, ok := inventory.CopperBulbStateProperties(engine.GetBlock(bulbPos.X, bulbPos.Y, bulbPos.Z))
	if !ok || !lit || !powered {
		t.Fatalf("wire-powered copper bulb=(lit %t, powered %t, valid %t), want true/true", lit, powered, ok)
	}
	if !engine.ToggleLever(leverPos) {
		t.Fatal("failed to unpower lever")
	}
	for range 4 {
		engine.Tick()
	}
	_, lit, powered, ok = inventory.CopperBulbStateProperties(engine.GetBlock(bulbPos.X, bulbPos.Y, bulbPos.Z))
	if !ok || !lit || powered {
		t.Fatalf("unpowered copper bulb=(lit %t, powered %t, valid %t), want true/false", lit, powered, ok)
	}
}

func TestComparatorReadsLitCopperBulb(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	bulbPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	comparatorPos := world.BlockPos{X: 9, Y: 64, Z: 8}
	engine.SetBlock(bulbPos.X, bulbPos.Y, bulbPos.Z, inventory.CopperBulbBlockState(inventory.FirstCopperBulbItem, true, false))
	engine.SetBlock(comparatorPos.X, comparatorPos.Y, comparatorPos.Z, inventory.ComparatorBlockState(1, false, false, 0))
	for range 4 {
		engine.Tick()
	}
	_, _, powered, output, ok := inventory.ComparatorStateProperties(engine.GetBlock(comparatorPos.X, comparatorPos.Y, comparatorPos.Z))
	if !ok || !powered || output != 15 {
		t.Fatalf("comparator reading lit copper bulb=(%t,%d,%t), want true/15/true", powered, output, ok)
	}
	engine.SetBlock(bulbPos.X, bulbPos.Y, bulbPos.Z, inventory.CopperBulbBlockState(inventory.FirstCopperBulbItem, false, false))
	for range 4 {
		engine.Tick()
	}
	_, _, powered, output, ok = inventory.ComparatorStateProperties(engine.GetBlock(comparatorPos.X, comparatorPos.Y, comparatorPos.Z))
	if !ok || powered || output != 0 {
		t.Fatalf("comparator reading unlit copper bulb=(%t,%d,%t), want false/0/true", powered, output, ok)
	}
}
