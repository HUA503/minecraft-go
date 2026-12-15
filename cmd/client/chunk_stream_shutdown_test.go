package main

import (
	"strings"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSaveAndQuitTimeoutKeepsStorageOpenWhileChunkJobRuns(t *testing.T) {
	root := t.TempDir()
	setTestUserConfigDir(t, root)
	storage, err := world.NewSaveManager(root)
	if err != nil {
		t.Fatal(err)
	}
	engine := sim.NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	engine.SetPaused(true)
	player := engine.AddPlayer("stream-drain", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	client := &Client{
		engine:                  engine,
		player:                  player,
		camera:                  render.NewCamera(0.5, 65.62, 0.5),
		saveMgr:                 storage,
		screenState:             ScreenPlaying,
		chunkStreamDrainTimeout: 20 * time.Millisecond,
		streamJobsIdle:          make(chan struct{}, 1),
		streamJobsPending:       make(map[chunkStreamKey]chunkStreamJob),
		streamJobsRunning:       make(map[chunkStreamKey]chunkStreamJob),
	}
	client.streamJobsActive = 1 // Model a read that has not returned yet.

	err = client.SaveAndQuitToTitle()
	if err == nil || !strings.Contains(err.Error(), "world storage remains open") {
		t.Fatalf("save with an active chunk job returned %v, want a bounded wait error", err)
	}
	if client.engine != engine || client.saveMgr != storage || client.player != player {
		t.Fatal("timed-out close discarded the world or its storage handle")
	}
	if client.screenState != ScreenPlaying || !client.quitSaveFailed.Load() {
		t.Fatal("timed-out close did not retain the paused world with a retryable error")
	}
	if err := storage.SaveLevel(&world.LevelData{LevelName: "still open"}); err != nil {
		t.Fatalf("storage was closed while the worker may still use it: %v", err)
	}
	client.streamJobsActive = 0
	if err := client.SaveAndQuitToTitle(); err != nil {
		t.Fatalf("retry close after the worker became idle: %v", err)
	}
}

func TestSaveAndQuitWaitsForMeshJobsBeforeClosingStorage(t *testing.T) {
	root := t.TempDir()
	setTestUserConfigDir(t, root)
	storage, err := world.NewSaveManager(root)
	if err != nil {
		t.Fatal(err)
	}
	engine := sim.NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	engine.SetPaused(true)
	player := engine.AddPlayer("mesh-drain", [16]byte{}, sim.Vec3{X: 0.5, Y: 64, Z: 0.5})
	key := [3]int32{0, 4, 0}
	client := &Client{
		engine:                  engine,
		player:                  player,
		camera:                  render.NewCamera(0.5, 65.62, 0.5),
		saveMgr:                 storage,
		screenState:             ScreenPlaying,
		chunkStreamDrainTimeout: 20 * time.Millisecond,
		meshJobsPending:         make(map[[3]int32]sectionMeshJob),
		meshJobsRunning:         map[[3]int32]sectionMeshJob{key: {key: key, engine: engine}},
	}

	err = client.SaveAndQuitToTitle()
	if err == nil || !strings.Contains(err.Error(), "section mesh jobs did not become idle") {
		t.Fatalf("save with an active mesh job returned %v, want bounded wait error", err)
	}
	if client.engine != engine || client.saveMgr != storage || client.player != player {
		t.Fatal("timed-out mesh drain discarded the world or its storage handle")
	}
	if err := storage.SaveLevel(&world.LevelData{LevelName: "still open during mesh drain"}); err != nil {
		t.Fatalf("storage was closed while a mesh job could still read it: %v", err)
	}

	client.meshJobsMu.Lock()
	delete(client.meshJobsRunning, key)
	client.meshJobsMu.Unlock()
	if err := client.SaveAndQuitToTitle(); err != nil {
		t.Fatalf("retry close after the mesh job became idle: %v", err)
	}
}
