package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func placeTestPiston(e *Engine, pos world.BlockPos, itemID int32, facing inventory.PistonFacing) {
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.PistonBlockState(itemID, facing))
	source := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z - 1}
	e.SetBlock(source.X, source.Y, source.Z, 76) // lit redstone torch
}

func TestPistonExtendsAndPushesOneBlock(t *testing.T) {
	e := NewEngine()
	base := world.BlockPos{X: 8, Y: 64, Z: 8}
	placeTestPiston(e, base, inventory.ItemPiston, inventory.PistonFacingEast)
	e.SetBlock(base.X+1, base.Y, base.Z, 1)
	e.Tick()
	item, facing, extended, ok := inventory.PistonStatePropertiesExtended(e.GetBlock(base.X, base.Y, base.Z))
	if !ok || item != inventory.ItemPiston || facing != inventory.PistonFacingEast || !extended {
		t.Fatalf("base state=(%d,%d,%t,%t), want extended east piston", item, facing, extended, ok)
	}
	if got := e.GetBlock(base.X+1, base.Y, base.Z); got != inventory.PistonHeadBlockState(inventory.PistonFacingEast, false, false) {
		t.Fatalf("piston head state=%d", got)
	}
	if got := e.GetBlock(base.X+2, base.Y, base.Z); got != 1 {
		t.Fatalf("pushed block state=%d, want stone", got)
	}
}

func TestPistonPushesTwelveBlocksButRejectsThirteen(t *testing.T) {
	for _, count := range []int{12, 13} {
		e := NewEngine()
		base := world.BlockPos{X: 1, Y: 64, Z: 8}
		placeTestPiston(e, base, inventory.ItemPiston, inventory.PistonFacingEast)
		for index := 0; index < count; index++ {
			state := int32(1)
			if index == 0 {
				state = 95 // stained glass is pushable
			}
			e.SetBlock(base.X+1+int32(index), base.Y, base.Z, state)
		}
		e.Tick()
		_, _, extended, ok := inventory.PistonStatePropertiesExtended(e.GetBlock(base.X, base.Y, base.Z))
		if count == 12 {
			if !ok || !extended || e.GetBlock(base.X+13, base.Y, base.Z) != 1 {
				t.Fatalf("twelve-block push failed; extended=%t ok=%t final=%d", extended, ok, e.GetBlock(base.X+13, base.Y, base.Z))
			}
			if e.GetBlock(base.X+2, base.Y, base.Z) != 95 {
				t.Fatal("stained glass was not pushed with the block chain")
			}
		} else if ok && extended {
			t.Fatal("piston extended through a 13-block chain")
		}
	}
}

func TestPistonDoesNotExtendIntoImmovableOrUnloadedSpace(t *testing.T) {
	for _, obstacle := range []int32{7, 49} { // bedrock and obsidian
		e := NewEngine()
		base := world.BlockPos{X: 8, Y: 64, Z: 8}
		placeTestPiston(e, base, inventory.ItemPiston, inventory.PistonFacingEast)
		e.SetBlock(base.X+1, base.Y, base.Z, obstacle)
		e.Tick()
		_, _, extended, ok := inventory.PistonStatePropertiesExtended(e.GetBlock(base.X, base.Y, base.Z))
		if !ok || extended || e.GetBlock(base.X+1, base.Y, base.Z) != obstacle {
			t.Errorf("obstacle %d should block extension (extended=%t ok=%t)", obstacle, extended, ok)
		}
	}

	e := NewEngine()
	base := world.BlockPos{X: 15, Y: 64, Z: 8}
	placeTestPiston(e, base, inventory.ItemPiston, inventory.PistonFacingEast)
	e.Tick()
	_, _, extended, ok := inventory.PistonStatePropertiesExtended(e.GetBlock(base.X, base.Y, base.Z))
	if !ok || extended {
		t.Fatal("piston extended into an unloaded adjacent chunk")
	}
}

func TestStickyPistonRetractsAndPullsOneBlock(t *testing.T) {
	e := NewEngine()
	base := world.BlockPos{X: 8, Y: 64, Z: 8}
	placeTestPiston(e, base, inventory.ItemStickyPiston, inventory.PistonFacingEast)
	e.SetBlock(base.X+2, base.Y, base.Z, 1)
	e.Tick()
	if _, _, extended, ok := inventory.PistonStatePropertiesExtended(e.GetBlock(base.X, base.Y, base.Z)); !ok || !extended {
		t.Fatal("sticky piston did not extend")
	}
	e.SetBlock(base.X, base.Y, base.Z-1, inventory.ItemAir)
	e.Tick()
	if _, _, extended, ok := inventory.PistonStatePropertiesExtended(e.GetBlock(base.X, base.Y, base.Z)); !ok || extended {
		t.Fatal("sticky piston did not retract")
	}
	if got := e.GetBlock(base.X+1, base.Y, base.Z); got != 1 {
		t.Fatalf("sticky piston did not pull block; front state=%d", got)
	}
	if got := e.GetBlock(base.X+2, base.Y, base.Z); got != inventory.ItemAir {
		t.Fatalf("sticky piston left source block behind: %d", got)
	}
}
