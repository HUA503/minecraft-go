package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestDaylightDetectorTracksTimeAndInversion(t *testing.T) {
	engine := NewEngine()
	engine.LoadChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.PlaceBlock(0, pos, inventory.ItemDaylightDetector) {
		t.Fatal("failed to place daylight detector")
	}
	engine.SetWorldTime(6000)
	state := engine.GetBlock(pos.X, pos.Y, pos.Z)
	power, inverted, ok := inventory.DaylightDetectorStateProperties(state)
	if !ok || inverted || power != 15 || redstoneSourcePower(state) != 15 {
		t.Fatalf("noon detector state=(power %d, inverted %t, valid %t), redstone=%d", power, inverted, ok, redstoneSourcePower(state))
	}
	engine.SetWorldTime(18000)
	state = engine.GetBlock(pos.X, pos.Y, pos.Z)
	power, inverted, ok = inventory.DaylightDetectorStateProperties(state)
	if !ok || inverted || power != 0 {
		t.Fatalf("midnight detector state=(power %d, inverted %t, valid %t)", power, inverted, ok)
	}
	if !engine.ToggleDaylightDetector(pos) {
		t.Fatal("failed to invert daylight detector")
	}
	state = engine.GetBlock(pos.X, pos.Y, pos.Z)
	state = engine.GetBlock(pos.X, pos.Y, pos.Z)
	power, inverted, ok = inventory.DaylightDetectorStateProperties(state)
	if !ok || !inverted || power != 15 {
		t.Fatalf("inverted midnight detector state=(power %d, inverted %t, valid %t)", power, inverted, ok)
	}
}

func TestDaylightDetectorPowersAdjacentRedstoneWire(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(9, 63, 8, inventory.ItemStone)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	detectorPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	wirePos := world.BlockPos{X: 9, Y: 64, Z: 8}
	if !engine.PlaceBlock(0, detectorPos, inventory.ItemDaylightDetector) || !engine.PlaceBlock(0, wirePos, inventory.ItemRedstoneDust) {
		t.Fatal("failed to place daylight detector or adjacent wire")
	}
	engine.SetWorldTime(6000)
	engine.Tick()
	if power, _, ok := inventory.RedstoneWireStateProperties(engine.GetBlock(wirePos.X, wirePos.Y, wirePos.Z)); !ok || power != 15 {
		t.Fatalf("noon wire power=(%d,%t), want 15", power, ok)
	}
	engine.SetWorldTime(18000)
	engine.Tick()
	if power, _, ok := inventory.RedstoneWireStateProperties(engine.GetBlock(wirePos.X, wirePos.Y, wirePos.Z)); !ok || power != 0 {
		t.Fatalf("midnight wire power=(%d,%t), want 0", power, ok)
	}
}
