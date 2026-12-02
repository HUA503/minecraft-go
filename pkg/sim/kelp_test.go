package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestKelpRequiresWaterAndSupportAndDropsItself(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("kelp-test", [16]byte{}, Vec3{X: 8.5, Y: 70, Z: 8.5})
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemKelp, Count: 2}
	if engine.PlaceBlock(player.ID, pos, inventory.ItemKelp) {
		t.Fatal("kelp placed in air")
	}
	if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) || !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, 9) {
		t.Fatal("failed to prepare the supported water column")
	}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemKelp) {
		t.Fatal("kelp did not replace supported water")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemKelp {
		t.Fatalf("placed kelp state = %d, want %d", got, inventory.ItemKelp)
	}
	if held := player.Inventory.GetSelectedItem(); held.ItemID != inventory.ItemKelp || held.Count != 1 {
		t.Fatalf("kelp stack after placement = %+v, want one kelp", held)
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemKelp {
		t.Fatalf("breaking kelp returned %d, want %d", got, inventory.ItemKelp)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); !inventory.IsWaterBlock(got) {
		t.Fatalf("breaking kelp left state %d, want source water", got)
	}
	if held := player.Inventory.GetSelectedItem(); held.ItemID != inventory.ItemKelp || held.Count != 2 {
		t.Fatalf("kelp stack after breaking = %+v, want two kelp", held)
	}
}

func TestKelpRandomTickGrowthAndHeightLimit(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemDirt)
	for y := int32(64); y <= 89; y++ {
		chunk.SetBlock(8, y, 8, 9) // source water
	}
	engine.LoadChunk(world.ChunkPos{}, chunk)
	for y := int32(64); y < 88; y++ {
		if !engine.SetBlockChecked(8, y, 8, inventory.ItemKelp) {
			t.Fatalf("set kelp segment y=%d", y)
		}
	}
	engine.randomTickState = seedForBambooGrowthRoll()
	engine.mu.Lock()
	grown := engine.randomTickKelpLocked(world.BlockPos{X: 8, Y: 87, Z: 8})
	engine.mu.Unlock()
	if !grown || engine.GetBlock(8, 88, 8) != inventory.ItemKelp {
		t.Fatal("kelp did not grow into the source water above")
	}

	// A stalk already at its 25-segment cap cannot grow into more water.
	for y := int32(64); y < 89; y++ {
		if !engine.SetBlockChecked(8, y, 8, inventory.ItemKelp) {
			t.Fatalf("set capped kelp segment y=%d", y)
		}
	}
	engine.randomTickState = seedForBambooGrowthRoll()
	engine.mu.Lock()
	grown = engine.randomTickKelpLocked(world.BlockPos{X: 8, Y: 88, Z: 8})
	engine.mu.Unlock()
	if grown || engine.GetBlock(8, 89, 8) != 9 {
		t.Fatal("kelp exceeded the 25-segment growth cap")
	}
}

func TestKelpRandomTickNeedsWaterAndOverworld(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemDirt)
	chunk.SetBlock(8, 64, 8, inventory.ItemKelp)
	chunk.SetBlock(8, 65, 8, inventory.ItemAir)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	engine.randomTickState = seedForBambooGrowthRoll()
	engine.mu.Lock()
	grown := engine.randomTickKelpLocked(world.BlockPos{X: 8, Y: 64, Z: 8})
	engine.mu.Unlock()
	if grown {
		t.Fatal("kelp grew into air without water")
	}

	chunk.SetBlock(8, 65, 8, 9)
	engine.CurrentDimension = 1
	engine.randomTickState = seedForBambooGrowthRoll()
	engine.mu.Lock()
	grown = engine.randomTickKelpLocked(world.BlockPos{X: 8, Y: 64, Z: 8})
	engine.mu.Unlock()
	if grown {
		t.Fatal("kelp grew outside the overworld")
	}
}

func TestBreakingKelpRemovesUpperStalkAndCollectsDrops(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("kelp-break-test", [16]byte{}, Vec3{X: 8.5, Y: 70, Z: 8.5})
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemDirt)
	for y := int32(64); y <= 66; y++ {
		chunk.SetBlock(8, y, 8, inventory.ItemKelp)
	}
	engine.LoadChunk(world.ChunkPos{}, chunk)
	if got := engine.BreakBlock(player.ID, world.BlockPos{X: 8, Y: 64, Z: 8}); got != inventory.ItemKelp {
		t.Fatalf("breaking lower kelp segment returned item %d, want kelp", got)
	}
	for y := int32(64); y <= 66; y++ {
		if got := engine.GetBlock(8, y, 8); !inventory.IsWaterBlock(got) {
			t.Fatalf("kelp stalk break left state %d at y=%d, want source water", got, y)
		}
	}
	count := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemKelp {
			count += stack.Count
		}
	}
	if count != 3 {
		t.Fatalf("breaking three-segment kelp stalk yielded %d kelp, want 3", count)
	}
}
