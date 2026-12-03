package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestNetherVinesNeedNetherAndCorrectAttachment(t *testing.T) {
	engine := NewEngine()
	engine.SwitchDimension(1)
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 70, 8, inventory.ItemAir)
	chunk.SetBlock(8, 71, 8, inventory.ItemStone)
	chunk.SetBlock(10, 69, 8, inventory.ItemStone)
	engine.LoadChunkInDimension(1, world.ChunkPos{}, chunk)
	if !engine.PlaceBlock(0, world.BlockPos{X: 8, Y: 70, Z: 8}, inventory.ItemWeepingVines) {
		t.Fatal("weeping vines did not attach to a solid ceiling")
	}
	if got := engine.GetBlock(8, 70, 8); got != inventory.WeepingVineHead {
		t.Fatalf("placed weeping vines state=%d", got)
	}
	if !engine.PlaceBlock(0, world.BlockPos{X: 10, Y: 70, Z: 8}, inventory.ItemTwistingVines) {
		t.Fatal("twisting vines did not attach to solid ground")
	}
	if got := engine.GetBlock(10, 70, 8); got != inventory.TwistingVineHead {
		t.Fatalf("placed twisting vines state=%d", got)
	}
	if IsSolidBlock(inventory.TwistingVineHead) || len(BlockCollisionAABBs(inventory.TwistingVineHead, 10, 70, 8)) != 0 {
		t.Fatal("Nether vine blocks should be climbable and non-colliding")
	}
	if engine.PlaceBlock(0, world.BlockPos{X: 9, Y: 70, Z: 8}, inventory.ItemWeepingVines) {
		t.Fatal("weeping vines placed without ceiling support")
	}
}

func TestRemovingNetherVineSupportClearsUnsupportedStalk(t *testing.T) {
	for _, tc := range []struct {
		name     string
		supportY int32
		states   []int32
	}{
		{"weeping", 72, []int32{inventory.WeepingVinePlant, inventory.WeepingVineHead}},
		{"twisting", 69, []int32{inventory.TwistingVinePlant, inventory.TwistingVineHead}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			engine.SwitchDimension(1)
			chunk := world.NewChunk(world.ChunkPos{})
			chunk.SetBlock(8, tc.supportY, 8, inventory.ItemStone)
			if tc.name == "weeping" {
				chunk.SetBlock(8, tc.supportY-1, 8, tc.states[0])
				chunk.SetBlock(8, tc.supportY-2, 8, tc.states[1])
			} else {
				chunk.SetBlock(8, tc.supportY+1, 8, tc.states[0])
				chunk.SetBlock(8, tc.supportY+2, 8, tc.states[1])
			}
			engine.LoadChunkInDimension(1, world.ChunkPos{}, chunk)
			engine.BreakBlock(0, world.BlockPos{X: 8, Y: tc.supportY, Z: 8})
			if engine.GetBlock(8, tc.supportY-1, 8) != inventory.ItemAir || engine.GetBlock(8, tc.supportY-2, 8) != inventory.ItemAir ||
				engine.GetBlock(8, tc.supportY+1, 8) != inventory.ItemAir || engine.GetBlock(8, tc.supportY+2, 8) != inventory.ItemAir {
				t.Fatal("stalk remained after its support was removed")
			}
		})
	}
}

func TestNetherVineGrowthExtendsCorrectlyAndStopsAt25(t *testing.T) {
	for _, tc := range []struct {
		name     string
		item     int32
		head     int32
		plant    int32
		y, nextY int32
		wantNext int32
	}{
		{"weeping", inventory.ItemWeepingVines, inventory.WeepingVineHead, inventory.WeepingVinePlant, 70, 69, inventory.WeepingVineHead},
		{"twisting", inventory.ItemTwistingVines, inventory.TwistingVineHead, inventory.TwistingVinePlant, 70, 71, inventory.TwistingVineHead},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			engine.SwitchDimension(1)
			chunk := world.NewChunk(world.ChunkPos{})
			chunk.SetBlock(8, tc.y, 8, tc.head)
			engine.LoadChunkInDimension(1, world.ChunkPos{}, chunk)
			engine.randomTickState = seedForVineGrowthRoll()
			engine.mu.Lock()
			grown := engine.randomTickNetherVineLocked(world.BlockPos{X: 8, Y: tc.y, Z: 8})
			engine.mu.Unlock()
			if !grown || engine.GetBlock(8, tc.y, 8) != tc.plant || engine.GetBlock(8, tc.nextY, 8) != tc.wantNext {
				t.Fatalf("growth result=%v current=%d next=%d", grown, engine.GetBlock(8, tc.y, 8), engine.GetBlock(8, tc.nextY, 8))
			}

			capEngine := NewEngine()
			capEngine.SwitchDimension(1)
			capChunk := world.NewChunk(world.ChunkPos{})
			for offset := int32(0); offset < 25; offset++ {
				y := tc.y - offset
				if tc.item == inventory.ItemWeepingVines {
					y = tc.y + offset
				}
				state := tc.plant
				if offset == 0 {
					state = tc.head
				}
				capChunk.SetBlock(8, y, 8, state)
			}
			capEngine.LoadChunkInDimension(1, world.ChunkPos{}, capChunk)
			capEngine.randomTickState = seedForVineGrowthRoll()
			capEngine.mu.Lock()
			grewPastLimit := capEngine.randomTickNetherVineLocked(world.BlockPos{X: 8, Y: tc.y, Z: 8})
			capEngine.mu.Unlock()
			if grewPastLimit {
				t.Fatal("stalk grew past the 25-segment cap")
			}
		})
	}
}
