package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBellPlacementRequiresAndUsesItsSupport(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("bell-support", [16]byte{}, Vec3{X: 2, Y: 70, Z: 2})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBell, Count: 6}
	unsupported := inventory.BellBlockState(inventory.BellFacingNorth, inventory.BellAttachmentFloor, false)
	if engine.PlaceBlock(player.ID, world.BlockPos{X: 20, Y: 64, Z: 20}, unsupported) {
		t.Fatal("bell placed without its floor support")
	}

	tests := []struct {
		name    string
		state   int32
		support world.BlockPos
	}{
		{"floor", inventory.BellBlockState(inventory.BellFacingNorth, inventory.BellAttachmentFloor, false), world.BlockPos{X: 8, Y: 63, Z: 8}},
		{"ceiling", inventory.BellBlockState(inventory.BellFacingEast, inventory.BellAttachmentCeiling, false), world.BlockPos{X: 9, Y: 65, Z: 8}},
		{"wall-north", inventory.BellBlockState(inventory.BellFacingNorth, inventory.BellAttachmentSingleWall, false), world.BlockPos{X: 10, Y: 64, Z: 7}},
		{"wall-south", inventory.BellBlockState(inventory.BellFacingSouth, inventory.BellAttachmentDoubleWall, false), world.BlockPos{X: 11, Y: 64, Z: 9}},
		{"wall-east", inventory.BellBlockState(inventory.BellFacingEast, inventory.BellAttachmentSingleWall, false), world.BlockPos{X: 13, Y: 64, Z: 8}},
		{"wall-west", inventory.BellBlockState(inventory.BellFacingWest, inventory.BellAttachmentSingleWall, false), world.BlockPos{X: 13, Y: 64, Z: 8}},
	}
	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pos := world.BlockPos{X: 8 + int32(index), Y: 64, Z: 8}
			if test.name == "floor" {
				pos = world.BlockPos{X: 8, Y: 64, Z: 8}
			} else if test.name == "ceiling" {
				pos = world.BlockPos{X: 9, Y: 64, Z: 8}
			} else if test.name == "wall-north" {
				pos = world.BlockPos{X: 10, Y: 64, Z: 8}
			} else if test.name == "wall-south" {
				pos = world.BlockPos{X: 11, Y: 64, Z: 8}
			} else if test.name == "wall-east" {
				pos = world.BlockPos{X: 12, Y: 64, Z: 8}
			} else {
				pos = world.BlockPos{X: 14, Y: 64, Z: 8}
			}
			if !engine.SetBlockChecked(test.support.X, test.support.Y, test.support.Z, inventory.ItemStone) {
				t.Fatal("failed to seed bell support")
			}
			if !engine.PlaceBlock(player.ID, pos, test.state) {
				t.Fatalf("supported placement failed: bell=%v support=%v", pos, test.support)
			}
			if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != test.state {
				t.Fatalf("placed state=%d, want %d", got, test.state)
			}
		})
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("remaining bell stack=%d, want 0 after six valid placements", got)
	}
}

func TestBreakingBellSupportDropsBell(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("bell-support-break", [16]byte{}, Vec3{X: 2, Y: 70, Z: 2})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	support := world.BlockPos{X: 8, Y: 64, Z: 9}
	state := inventory.BellBlockState(inventory.BellFacingSouth, inventory.BellAttachmentSingleWall, false)
	engine.SetBlock(pos.X, pos.Y, pos.Z, state)
	engine.SetBlock(support.X, support.Y, support.Z, inventory.ItemStone)

	engine.BreakBlock(player.ID, support)
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("unsupported bell state=%d, want air", got)
	}
	count := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemBell {
			count += stack.Count
		}
	}
	if count != 1 {
		t.Fatalf("player received %d bells after support removal, want 1", count)
	}
}
