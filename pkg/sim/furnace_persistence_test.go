package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSavedFurnacesRoundTripAndRemainDimensionScoped(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 4, Y: 64, Z: -8}
	engine.UpdateFurnace(pos, func(overworld inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		overworld.InputSlot = inventory.ItemStack{ItemID: 15, Count: 2}
		overworld.FuelSlot = inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1}
		overworld.BurnTimeRemaining = 600
		overworld.MaxBurnTime = 1600
		overworld.CookTimeProgress = 75
		return overworld
	})

	engine.SwitchDimension(1)
	engine.UpdateFurnace(pos, func(nether inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		nether.OutputSlot = inventory.ItemStack{ItemID: inventory.ItemGoldIngot, Count: 3}
		return nether
	})

	saved := engine.SavedFurnaces()
	if len(saved) != 2 || saved[0].Dimension != 0 || saved[1].Dimension != 1 {
		t.Fatalf("dimensioned furnace snapshot = %+v", saved)
	}
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create world storage: %v", err)
	}
	defer storage.Close()
	if err := storage.SaveLevel(&world.LevelData{Seed: 1, LevelName: "furnace round trip", Furnaces: saved}); err != nil {
		t.Fatalf("save furnace data: %v", err)
	}
	level, err := storage.LoadLevel()
	if err != nil {
		t.Fatalf("load furnace data: %v", err)
	}

	restored := NewEngine()
	if err := restored.RestoreFurnaces(level.Furnaces); err != nil {
		t.Fatalf("restore furnaces: %v", err)
	}
	if got := restored.FurnaceSnapshot(pos); got.InputSlot.ItemID != 15 || got.InputSlot.Count != 2 || !got.OutputSlot.IsEmpty() {
		t.Fatalf("restored Overworld furnace = %+v", got)
	}
	restored.SwitchDimension(1)
	if got := restored.FurnaceSnapshot(pos); got.OutputSlot.ItemID != inventory.ItemGoldIngot || got.OutputSlot.Count != 3 || got.InputSlot.ItemID != 0 {
		t.Fatalf("restored Nether furnace = %+v", got)
	}
	restored.SwitchDimension(0)
	if got := restored.FurnaceSnapshot(pos); got.InputSlot.ItemID != 15 || got.InputSlot.Count != 2 || got.BurnTimeRemaining != 600 || got.CookTimeProgress != 75 {
		t.Fatalf("restored Overworld furnace after dimension switch = %+v", got)
	}
}

func TestFurnaceSnapshotIsDetachedFromEngineState(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 2, Y: 70, Z: 3}
	engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		furnace.InputSlot = inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1}
		return furnace
	})

	snapshot := engine.FurnaceSnapshot(pos)
	snapshot.InputSlot.Count = 64
	if got := engine.FurnaceSnapshot(pos).InputSlot.Count; got != 1 {
		t.Fatalf("mutating detached snapshot changed engine state: got count %d, want 1", got)
	}

	engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		furnace.InputSlot.Count++
		return furnace
	})
	if got := engine.FurnaceSnapshot(pos).InputSlot.Count; got != 2 {
		t.Fatalf("locked update did not persist: got count %d, want 2", got)
	}
}
