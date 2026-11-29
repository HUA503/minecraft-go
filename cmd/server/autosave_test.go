package main

import (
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
