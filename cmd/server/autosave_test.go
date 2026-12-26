package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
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

func TestServerAutosaveRestoresPlayerByUUID(t *testing.T) {
	worldDir := t.TempDir()
	server := NewServer("127.0.0.1:0", worldDir)
	if server.saveManager == nil {
		t.Fatal("server did not initialize world storage")
	}
	playerUUID := [16]byte{0x11, 0x22, 0x33}
	player := server.simEngine.AddPlayer("persistent-player", playerUUID, sim.Vec3{X: 3.5, Y: 70, Z: -9.5})
	player.Yaw, player.Pitch = 80, -5
	player.Health, player.Hunger, player.Saturation = 14, 13, 4
	player.Inventory.SelectedHotbar = 7
	player.Inventory.Slots[7] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 23}
	if err := server.saveWorldState(); err != nil {
		t.Fatalf("save world and player state: %v", err)
	}
	if err := server.Stop(); err != nil {
		t.Fatalf("stop first server: %v", err)
	}

	restarted := NewServer("127.0.0.1:0", worldDir)
	defer restarted.Stop()
	login := &protocol.LoginStartPacket{Username: "persist_player", PlayerUUID: playerUUID}
	var loginBytes bytes.Buffer
	if err := login.Encode(&loginBytes); err != nil {
		t.Fatal(err)
	}
	session := &ClientSession{
		ID: 1, server: restarted, state: protocol.StateLogin,
		outbound: make(chan protocol.Packet, 128), done: make(chan struct{}),
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x00, Data: loginBytes.Bytes()}); err != nil {
		t.Fatalf("login with saved player data: %v", err)
	}
	var restored *sim.PlayerEntity
	for _, active := range restarted.simEngine.GetPlayerList() {
		if active.UUID == playerUUID {
			copy := active
			restored = &copy
			break
		}
	}
	if restored == nil {
		t.Fatal("login did not create the saved player")
	}
	if restored.Position != player.Position || restored.Yaw != 80 || restored.Pitch != -5 || restored.Health != 14 || restored.Hunger != 13 ||
		restored.Inventory.SelectedHotbar != 7 || restored.Inventory.Slots[7].ItemID != inventory.ItemDiamond || restored.Inventory.Slots[7].Count != 23 {
		t.Fatalf("login did not restore player state: %+v", restored)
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
	if err := server.simEngine.CloseStorage(); err != nil {
		t.Fatalf("close rejected startup storage for test cleanup: %v", err)
	}
}

func TestServerStopKeepsStorageOpenUntilSaveRetrySucceeds(t *testing.T) {
	worldDir := t.TempDir()
	levelPath := filepath.Join(worldDir, "level.dat")
	original := []byte("preserve invalid metadata while shutdown save is blocked")
	server := NewServer("127.0.0.1:0", worldDir)
	if server.startupErr != nil || server.saveManager == nil {
		t.Fatalf("test setup did not initialize valid storage: %v", server.startupErr)
	}
	defer func() {
		if err := server.Stop(); err != nil {
			_ = server.simEngine.CloseStorage()
		}
	}()
	server.simEngine.SetBlock(1, 64, 1, inventory.ItemStone)
	if err := os.WriteFile(levelPath, original, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := server.Stop(); err == nil {
		t.Fatal("shutdown unexpectedly succeeded after level metadata became unreadable")
	}
	select {
	case <-server.stopDone:
		t.Fatal("server reported shutdown complete after a failed save")
	default:
	}
	if server.simEngine.Storage == nil {
		t.Fatal("storage was closed after a failed shutdown save")
	}
	afterFailure, err := os.ReadFile(levelPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterFailure) != string(original) {
		t.Fatal("failed shutdown save modified the unreadable level metadata")
	}
	persistedChunk, err := server.saveManager.LoadChunk(world.ChunkPos{X: 0, Z: 0})
	if err != nil || persistedChunk.GetBlock(1, 64, 1) != inventory.ItemStone {
		t.Fatalf("dirty chunk was not durably saved before metadata error: chunk=%v err=%v", persistedChunk, err)
	}

	// Simulate the user repairing the unreadable metadata file, then retry the
	// same shutdown. The server must still have an open SaveManager at this point.
	if err := os.Remove(levelPath); err != nil {
		t.Fatal(err)
	}
	if err := server.Stop(); err != nil {
		t.Fatalf("retry shutdown after fixing metadata: %v", err)
	}
	select {
	case <-server.stopDone:
	default:
		t.Fatal("successful retry did not complete shutdown")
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
	if err := server.Stop(); err == nil {
		t.Fatal("shutdown unexpectedly succeeded despite startup corruption")
	}
	if err := server.simEngine.CloseStorage(); err != nil {
		t.Fatalf("close rejected startup storage for test cleanup: %v", err)
	}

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
