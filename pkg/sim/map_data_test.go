package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestEngineMapCreationUpdateAndRestartPersistence(t *testing.T) {
	dir := t.TempDir()
	storage, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	first, err := engine.CreateMap(-121, 73, 2)
	if err != nil || first.ID != 0 || first.Dimension != world.MapDimensionOverworld || first.CenterX != -121 || first.CenterZ != 73 {
		t.Fatalf("first map = %+v err=%v", first, err)
	}
	colors := make([]byte, world.MapDataSide*world.MapDataSide)
	for index := range colors {
		colors[index] = byte((index * 29) % 256)
	}
	var wantColors [world.MapDataSide * world.MapDataSide]byte
	copy(wantColors[:], colors)
	if err := engine.UpdateMapColors(first.ID, colors); err != nil {
		t.Fatalf("update map: %v", err)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatalf("close first storage: %v", err)
	}

	reopened, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	engine2 := NewEngine()
	if err := engine2.SetStorage(reopened); err != nil {
		t.Fatal(err)
	}
	defer engine2.CloseStorage()
	got, ok, err := engine2.MapSnapshot(first.ID)
	if err != nil || !ok || got.ID != first.ID {
		t.Fatalf("reloaded map = id=%d present=%v err=%v", got.ID, ok, err)
	}
	if got.Colors != wantColors {
		t.Fatal("reloaded map lost its color raster")
	}
	second, err := engine2.CreateMap(0, 0, 0)
	if err != nil || second.ID != 1 {
		t.Fatalf("second map id = %d err=%v, want 1", second.ID, err)
	}
}

func TestEngineMapsWorkWithoutStorageAndValidateRaster(t *testing.T) {
	engine := NewEngine()
	first, err := engine.CreateMap(12, -8, 0)
	if err != nil || first.ID != 0 {
		t.Fatalf("in-memory map = %+v err=%v", first, err)
	}
	if _, err := engine.CreateMap(0, 0, 5); err == nil {
		t.Fatal("accepted out-of-range map scale")
	}
	if err := engine.UpdateMapColors(first.ID, make([]byte, 10)); err == nil {
		t.Fatal("accepted incomplete map raster")
	}
	if err := engine.UpdateMapColors(99, make([]byte, world.MapDataSide*world.MapDataSide)); err == nil {
		t.Fatal("updated absent map ID")
	}
}

func TestCreateMapForPlayerUsesCurrentPositionAndDimension(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("mapper", [16]byte{}, Vec3{X: -12.4, Y: 70, Z: 34.9})
	engine.SwitchDimension(1)
	data, err := engine.CreateMapForPlayer(player.ID, 1)
	if err != nil || data.ID != 0 || data.Dimension != world.MapDimensionNether || data.CenterX != -13 || data.CenterZ != 34 {
		t.Fatalf("player map = %+v err=%v", data, err)
	}
}
