package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestAdvanceSimulationIgnoresNonFiniteFrameDeltas(t *testing.T) {
	client := &Client{engine: sim.NewEngine(), screenState: ScreenPlaying}
	for _, dt := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		client.AdvanceSimulation(dt)
	}
	if client.engine.TickCount != 0 {
		t.Fatalf("invalid frame deltas advanced the simulation to tick %d", client.engine.TickCount)
	}
	client.AdvanceSimulation(0.05)
	if client.engine.TickCount != 1 {
		t.Fatalf("valid frame delta after invalid input advanced to tick %d, want 1", client.engine.TickCount)
	}
}

func TestAdvanceSimulationCapsCatchUpAfterLongPause(t *testing.T) {
	client := &Client{engine: sim.NewEngine(), screenState: ScreenPlaying}
	client.AdvanceSimulation(60)
	if client.engine.TickCount != 5 {
		t.Fatalf("long frame delta advanced to tick %d, want 5 ticks maximum", client.engine.TickCount)
	}
}

func TestSimulationTickPanicPausesWorldAndRecordsDiagnostic(t *testing.T) {
	configRoot := t.TempDir()
	setTestUserConfigDir(t, configRoot)
	client := &Client{engine: sim.NewEngine()}

	if client.runSimulationTick(func() { panic("injected simulation failure") }) {
		t.Fatal("panicking simulation tick was reported as successful")
	}
	if !client.simulationTickFailed.Load() {
		t.Fatal("simulation failure was not retained by the client")
	}
	if !client.showPauseMenu {
		t.Fatal("client did not open the pause menu after a tick panic")
	}
	if !client.engine.IsPaused {
		t.Fatal("world simulation was not paused after a tick panic")
	}
	called := false
	if client.runSimulationTick(func() { called = true }) || called {
		t.Fatal("client continued simulation after the first tick panic")
	}
	logContents, err := os.ReadFile(filepath.Join(configRoot, "minecraft-go", "crash.log"))
	if err != nil {
		t.Fatalf("read crash log: %v", err)
	}
	for _, want := range []string{"singleplayer simulation tick", "injected simulation failure", "TestSimulationTickPanicPausesWorldAndRecordsDiagnostic"} {
		if !strings.Contains(string(logContents), want) {
			t.Errorf("crash log is missing %q: %s", want, logContents)
		}
	}
}

func TestDiscardFailedWorldPreservesLastSuccessfulChunkSave(t *testing.T) {
	worldDir := filepath.Join(t.TempDir(), "world")
	storage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	baseline := world.NewChunk(world.ChunkPos{})
	baseline.SetBlock(0, 0, 0, 1)
	if err := storage.SaveChunk(baseline); err != nil {
		t.Fatal(err)
	}

	engine := sim.NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	loaded, err := storage.LoadChunk(world.ChunkPos{})
	if err != nil {
		t.Fatal(err)
	}
	engine.LoadGeneratedChunkInDimension(0, world.ChunkPos{}, loaded)
	if !engine.SetBlockChecked(1, 0, 0, 2) {
		t.Fatal("failed to create an unsaved world edit")
	}
	client := &Client{engine: engine, saveMgr: storage, screenState: ScreenPlaying}
	client.simulationTickFailed.Store(true)

	if err := client.discardFailedWorldToTitle(); err != nil {
		t.Fatalf("discard failed world: %v", err)
	}
	if client.engine != nil || client.player != nil || client.screenState != ScreenTitle {
		t.Fatal("discard did not return the client to the title screen")
	}

	reopened, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved, err := reopened.LoadChunk(world.ChunkPos{})
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.GetBlock(0, 0, 0); got != 1 {
		t.Fatalf("last successful saved block = %d, want 1", got)
	}
	if got := saved.GetBlock(1, 0, 0); got != 0 {
		t.Fatalf("failed-tick in-memory edit reached disk: got %d", got)
	}
}

func TestWindowShutdownAfterFailedWorldStartDoesNotSavePartialChunkState(t *testing.T) {
	worldDir := filepath.Join(t.TempDir(), "world")
	storage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	baseline := world.NewChunk(world.ChunkPos{})
	baseline.SetBlock(0, 0, 0, 1)
	if err := storage.SaveChunk(baseline); err != nil {
		t.Fatal(err)
	}

	engine := sim.NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	loaded, err := storage.LoadChunk(world.ChunkPos{})
	if err != nil {
		t.Fatal(err)
	}
	engine.LoadGeneratedChunkInDimension(0, world.ChunkPos{}, loaded)
	if !engine.SetBlockChecked(1, 0, 0, 2) {
		t.Fatal("failed to create an unsaved partial-start edit")
	}
	client := &Client{
		engine:          engine,
		saveMgr:         storage,
		currentWorldDir: worldDir,
		screenState:     ScreenPlaying,
	}
	client.worldStartFailed.Store(true)

	if err := client.shutdownWorldAfterWindow(); err != nil {
		t.Fatalf("shutdown after failed world start: %v", err)
	}
	if client.engine != nil || client.saveMgr != nil || client.player != nil || client.screenState != ScreenTitle {
		t.Fatal("failed world start cleanup did not release the partial world and return to title")
	}

	reopened, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved, err := reopened.LoadChunk(world.ChunkPos{})
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.GetBlock(0, 0, 0); got != 1 {
		t.Fatalf("last successful saved block = %d, want 1", got)
	}
	if got := saved.GetBlock(1, 0, 0); got != 0 {
		t.Fatalf("partial world-start edit reached disk: got %d", got)
	}
}
