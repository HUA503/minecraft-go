package sim

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSaveAllDoesNotHoldSimulationLockDuringChunkWrite(t *testing.T) {
	engine := NewEngine()
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	engine.SetBlock(5, 65, 5, 57)

	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	saveDone := make(chan error, 1)
	go func() {
		saveDone <- engine.saveAllWithChunkWriter(func(_ *world.SaveManager, _ *world.Chunk) error {
			close(writeStarted)
			<-releaseWrite
			return nil
		})
	}()
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		close(releaseWrite)
		t.Fatal("autosave did not reach the chunk writer")
	}

	tickDone := make(chan struct{})
	go func() {
		engine.Tick()
		close(tickDone)
	}()
	select {
	case <-tickDone:
	case <-time.After(time.Second):
		close(releaseWrite)
		<-saveDone
		t.Fatal("simulation tick waited for the chunk writer to finish")
	}

	close(releaseWrite)
	select {
	case err := <-saveDone:
		if err != nil {
			t.Fatalf("SaveAll returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("SaveAll did not finish after releasing the chunk writer")
	}
}

func TestWithHealthySimulationWaitsForTickFailureTransition(t *testing.T) {
	engine := NewEngine()
	engine.mobMu.Lock()
	commitCalled := false
	commitDone := make(chan error, 1)
	go func() {
		commitDone <- engine.WithHealthySimulation(func() error {
			commitCalled = true
			return nil
		})
	}()
	// Tick marks a panic while holding mobMu. Publish the failure before
	// allowing the autosave commit to pass its health check.
	engine.tickFailed.Store(true)
	engine.mobMu.Unlock()
	select {
	case err := <-commitDone:
		if !errors.Is(err, ErrSimulationTickPanicked) {
			t.Fatalf("WithHealthySimulation() error = %v, want tick failure", err)
		}
	case <-time.After(time.Second):
		t.Fatal("healthy-simulation commit did not unblock")
	}
	if commitCalled {
		t.Fatal("persistence commit ran after simulation tick failure")
	}
}

func TestUnloadChunkDoesNotHoldSimulationLockDuringChunkWrite(t *testing.T) {
	engine := NewEngine()
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	engine.SetBlock(5, 65, 5, 57)

	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	unloadDone := make(chan error, 1)
	go func() {
		unloadDone <- engine.unloadChunkInDimensionWithWriter(0, world.ChunkPos{}, func(_ *world.SaveManager, _ *world.Chunk) error {
			close(writeStarted)
			<-releaseWrite
			return nil
		})
	}()
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		close(releaseWrite)
		t.Fatal("chunk unload did not reach the chunk writer")
	}

	tickDone := make(chan struct{})
	go func() {
		engine.Tick()
		close(tickDone)
	}()
	select {
	case <-tickDone:
	case <-time.After(time.Second):
		close(releaseWrite)
		<-unloadDone
		t.Fatal("simulation tick waited for the chunk writer to finish")
	}

	close(releaseWrite)
	select {
	case err := <-unloadDone:
		if err != nil {
			t.Fatalf("UnloadChunk returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("UnloadChunk did not finish after releasing the writer")
	}
}

func TestUnloadChunkKeepsConcurrentChunkChangesLoaded(t *testing.T) {
	engine := NewEngine()
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	engine.SetBlock(5, 65, 5, 57)

	writeStarted := make(chan struct{})
	releaseWrite := make(chan struct{})
	unloadDone := make(chan error, 1)
	go func() {
		unloadDone <- engine.unloadChunkInDimensionWithWriter(0, world.ChunkPos{}, func(storage *world.SaveManager, snapshot *world.Chunk) error {
			close(writeStarted)
			<-releaseWrite
			return storage.SaveChunk(snapshot)
		})
	}()
	select {
	case <-writeStarted:
	case <-time.After(time.Second):
		close(releaseWrite)
		t.Fatal("chunk unload did not reach the chunk writer")
	}

	if !engine.SetBlockChecked(6, 65, 5, 58) {
		close(releaseWrite)
		t.Fatal("failed to mutate chunk while its snapshot was being written")
	}
	close(releaseWrite)
	select {
	case err := <-unloadDone:
		if err == nil {
			t.Fatal("UnloadChunk succeeded after the live chunk changed")
		}
	case <-time.After(time.Second):
		t.Fatal("UnloadChunk did not finish after releasing the writer")
	}

	chunk := engine.GetChunk(world.ChunkPos{})
	if chunk == nil || !chunk.IsDirty || chunk.GetBlock(6, 65, 5) != 58 {
		t.Fatal("chunk mutation was not retained in memory after stale-snapshot unload")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("SaveAll after cancelled unload returned %v", err)
	}
	saved, err := storage.LoadChunk(world.ChunkPos{})
	if err != nil {
		t.Fatal(err)
	}
	if saved == nil || saved.GetBlock(6, 65, 5) != 58 {
		t.Fatal("concurrent chunk mutation was not persisted by the follow-up save")
	}
}

func TestUnloadChunkWriterPanicClearsUnloadingState(t *testing.T) {
	engine := NewEngine()
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	engine.SetBlock(5, 65, 5, 57)

	err = engine.unloadChunkInDimensionWithWriter(0, world.ChunkPos{}, func(_ *world.SaveManager, _ *world.Chunk) error {
		panic("injected chunk writer panic")
	})
	if err == nil || !strings.Contains(err.Error(), "injected chunk writer panic") {
		t.Fatalf("expected recovered chunk writer panic, got %v", err)
	}
	engine.mu.RLock()
	_, stillUnloading := engine.unloadingChunks[chunkRuntimeKey{Dimension: 0, Position: world.ChunkPos{}}]
	chunk := engine.World[world.ChunkPos{}]
	engine.mu.RUnlock()
	if stillUnloading {
		t.Fatal("panic left the chunk marked as unloading")
	}
	if chunk == nil || !chunk.IsDirty {
		t.Fatal("panic removed the live chunk or cleared its dirty state")
	}
}
