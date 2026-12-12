package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChunkUnloadRetiresRuntimeStateAndRestoresSavedFurnace(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := NewEngine()
	defer e.CloseStorage()
	if err := e.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	pos := world.BlockPos{X: -8, Y: 65, Z: 8}
	cp := pos.ToChunkPos()
	if !e.PlaceBlock(0, pos, inventory.ItemFurnace) {
		t.Fatal("place furnace")
	}
	e.UpdateFurnace(pos, func(f inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		f.InputSlot = inventory.ItemStack{ItemID: inventory.ItemCobblestone, Count: 2}
		f.FuelSlot = inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1}
		return f
	})
	e.Tick()
	before := e.FurnaceSnapshot(pos)
	if before.BurnTimeRemaining == 0 {
		t.Fatal("fixture did not ignite")
	}
	other := FurnaceKey{Dimension: 1, Position: pos}
	e.furnaces[other] = inventory.NewFurnaceBlockEntity()
	e.SetBlock(-7, 65, 8, inventory.ItemHopper)
	e.SetBlock(-6, 65, 8, inventory.RepeaterBlockState(2, 1, false, false))
	e.SetBlock(-6, 65, 7, 152)
	e.SetBlock(-5, 65, 8, inventory.ComparatorBlockState(2, false, false, 0))
	e.SetBlock(-5, 65, 7, 152)
	e.tickRedstoneRepeatersLocked()
	e.tickRedstoneComparatorsLocked()
	if len(e.redstoneRepeaterTicks) == 0 || len(e.comparatorTicks) == 0 {
		t.Fatal("fixture did not queue circuit work")
	}
	if err := e.UnloadChunk(cp); err != nil {
		t.Fatal(err)
	}
	if e.World[cp] != nil || len(e.furnaces) != 1 || e.furnaces[other] == nil || len(e.hoppers) != 0 {
		t.Fatal("unload did not retire only the specified chunk's container state")
	}
	if len(e.redstoneRepeaters[0])+len(e.redstoneComparators[0])+len(e.redstoneRepeaterTicks)+len(e.comparatorTicks) != 0 {
		t.Fatal("pending circuit work survived unload")
	}
	for range 10 {
		e.Tick()
	}
	if _, err := e.GetChunkInDimensionWithError(0, cp); err != nil {
		t.Fatal(err)
	}
	if got := e.FurnaceSnapshot(pos); got != before {
		t.Fatalf("furnace changed while unloaded, burn=%d want %d", got.BurnTimeRemaining, before.BurnTimeRemaining)
	}
	e.Tick()
	if got := e.FurnaceSnapshot(pos).BurnTimeRemaining; got != before.BurnTimeRemaining-1 {
		t.Fatalf("loaded furnace did not resume, remaining=%d", got)
	}
}

func TestLegacyFurnaceWaitsUntilItsChunkIsLoaded(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 4, Y: 66, Z: 9}
	e.UpdateFurnace(pos, func(f inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		f.BurnTimeRemaining, f.MaxBurnTime = 20, 100
		return f
	})
	e.Tick()
	if got := e.FurnaceSnapshot(pos).BurnTimeRemaining; got != 20 {
		t.Fatalf("unloaded furnace continued burning, remaining=%d", got)
	}
}

func TestLegacyFurnaceMigratesBeforeCleanChunkUnload(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := NewEngine()
	defer e.CloseStorage()
	if err := e.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	pos := world.BlockPos{X: 4, Y: 66, Z: 9}
	cp := pos.ToChunkPos()
	chunk := world.NewChunk(cp)
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemFurnace)
	if err := storage.SaveChunk(chunk); err != nil {
		t.Fatal(err)
	}
	if err := e.RestoreFurnaces([]world.SavedFurnace{{
		X: pos.X, Y: pos.Y, Z: pos.Z, InputID: inventory.ItemCobblestone, InputCount: 4,
		BurnTimeRemaining: 20, MaxBurnTime: 100, CookTimeProgress: 30, CookTimeTotal: 200,
	}}); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if _, err := e.GetChunkInDimensionWithError(0, cp); err != nil {
			t.Fatal(err)
		}
		got := e.FurnaceSnapshot(pos)
		if got.InputSlot.Count != 4 || got.BurnTimeRemaining != 20 || got.CookTimeProgress != 30 {
			t.Fatalf("load %d lost legacy progress: count=%d remaining=%d progress=%d", i, got.InputSlot.Count, got.BurnTimeRemaining, got.CookTimeProgress)
		}
		if err := e.UnloadChunk(cp); err != nil {
			t.Fatal(err)
		}
	}
}
