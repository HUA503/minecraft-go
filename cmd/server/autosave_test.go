package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestServerAutosavePersistsDirtyChunkBeforeShutdown(t *testing.T) {
	server := NewServer("127.0.0.1:0", t.TempDir())
	if server.saveManager == nil {
		t.Fatal("server did not initialize world storage")
	}
	defer server.Stop()

	const x, y, z = int32(1), int32(64), int32(1)
	server.simEngine.SetBlock(x, y, z, inventory.ItemStone)
	server.startAutosaveLoop(10 * time.Millisecond)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		persisted, err := server.saveManager.LoadChunk(world.ChunkPos{X: 0, Z: 0})
		if err == nil && persisted.GetBlock(x, y, z) == inventory.ItemStone {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server autosave did not persist the dirty chunk before shutdown")
}

func TestServerStopRacingAutosaveStartDoesNotHang(t *testing.T) {
	server := NewServer("127.0.0.1:0", t.TempDir())
	started := make(chan struct{})
	go func() {
		server.startAutosaveLoop(time.Millisecond)
		close(started)
	}()
	stopped := make(chan struct{})
	go func() {
		server.Stop()
		close(stopped)
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("autosave start did not return while server stopped")
	}
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("server shutdown hung while racing autosave start")
	}
}

func TestServerRestartRestoresPersistedWorldClock(t *testing.T) {
	worldDir := t.TempDir()
	server := NewServer("127.0.0.1:0", worldDir)
	server.simEngine.SetWorldClock(98765, 18000)
	if err := server.saveWorldState(); err != nil {
		t.Fatalf("save world state: %v", err)
	}
	server.Stop()

	restarted := NewServer("127.0.0.1:0", worldDir)
	defer restarted.Stop()
	ticks, dayTime := restarted.simEngine.GetWorldClock()
	if ticks != 98765 || dayTime != 18000 {
		t.Fatalf("restored world clock = (%d, %d), want (98765, 18000)", ticks, dayTime)
	}
}

func TestServerDoesNotOverwriteUnreadableLevelMetadata(t *testing.T) {
	worldDir := t.TempDir()
	path := filepath.Join(worldDir, "level.dat")
	original := []byte("preserve this invalid metadata")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	server := NewServer("127.0.0.1:0", worldDir)
	if server.startupErr == nil {
		t.Fatal("server accepted unreadable persistent level metadata")
	}
	if err := server.Start(); err == nil {
		t.Fatal("server started with unreadable level metadata")
	}
	server.Stop()

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read level metadata after stop: %v", err)
	}
	if string(after) != string(original) {
		t.Fatalf("server overwrote unreadable level metadata: %q", after)
	}
}

func TestServerRefusesToReplaceCorruptSpawnChunk(t *testing.T) {
	worldDir := t.TempDir()
	regionDir := filepath.Join(worldDir, "region")
	if err := os.MkdirAll(regionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	regionPath := filepath.Join(regionDir, "r.0.0.mca")
	corruptRegion := make([]byte, 8192)
	// Chunk (0,0) points to sector 2, but the file has no payload sectors.
	copy(corruptRegion[:4], []byte{0, 0, 2, 1})
	if err := os.WriteFile(regionPath, corruptRegion, 0o600); err != nil {
		t.Fatal(err)
	}

	server := NewServer("127.0.0.1:0", worldDir)
	if server.startupErr == nil {
		t.Fatal("server accepted a corrupt persisted spawn chunk")
	}
	if err := server.Start(); err == nil {
		t.Fatal("server started despite a corrupt persisted spawn chunk")
	}
	server.Stop()

	after, err := os.ReadFile(regionPath)
	if err != nil {
		t.Fatalf("read region after rejected startup: %v", err)
	}
	if string(after) != string(corruptRegion) {
		t.Fatal("server modified the corrupt region during rejected startup")
	}
}

func TestServerRefusesToStartWhenRequestedWorldStorageIsUnavailable(t *testing.T) {
	worldDir := filepath.Join(t.TempDir(), "world-path-is-a-file")
	original := []byte("keep this file intact")
	if err := os.WriteFile(worldDir, original, 0o600); err != nil {
		t.Fatal(err)
	}
	server := NewServer("127.0.0.1:0", worldDir)
	if server.startupErr == nil {
		t.Fatal("server silently accepted unavailable persistent storage")
	}
	if err := server.Start(); err == nil {
		t.Fatal("server started without the requested persistent storage")
	}
	server.Stop()

	after, err := os.ReadFile(worldDir)
	if err != nil {
		t.Fatalf("read requested storage path after rejected startup: %v", err)
	}
	if string(after) != string(original) {
		t.Fatal("server modified the unavailable storage path")
	}
}
