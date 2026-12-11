package sim

import (
	"errors"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLoadedSectionOccupancyDoesNotReadStoredChunk(t *testing.T) {
	worldDir := t.TempDir()
	seedStorage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	chunk := world.NewChunk(world.ChunkPos{X: 2, Z: -1})
	chunk.SetBlock(32, 70, -1, 1)
	if err := seedStorage.SaveChunk(chunk); err != nil {
		t.Fatalf("seed chunk: %v", err)
	}
	if err := seedStorage.Close(); err != nil {
		t.Fatal(err)
	}

	storage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		_ = storage.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = engine.CloseStorage() })

	sections, resident := engine.NonEmptyLoadedChunkSectionsInDimension(0, chunk.Pos)
	if resident {
		t.Fatal("stored but not resident chunk reported as loaded")
	}
	if sections != ([world.NumSections]bool{}) {
		t.Fatalf("missing chunk occupancy = %v, want an empty result", sections)
	}
	if engine.IsChunkLoadedInDimension(0, chunk.Pos) {
		t.Fatal("resident-only occupancy query loaded the chunk from storage")
	}
}

func TestSetStorageSameManagerIsIdempotentAndReleasesAllLocks(t *testing.T) {
	worldDir := t.TempDir()
	storage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		_ = storage.Close()
		t.Fatal(err)
	}
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("second SetStorage with same manager: %v", err)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatalf("close engine storage: %v", err)
	}

	reopened, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatalf("world lock leaked after idempotent SetStorage: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSetStorageRejectsReplacingAttachedManager(t *testing.T) {
	storageA, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	storageB, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		_ = storageA.Close()
		t.Fatal(err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storageA); err != nil {
		_ = storageA.Close()
		_ = storageB.Close()
		t.Fatal(err)
	}
	if err := engine.SetStorage(storageB); !errors.Is(err, ErrStorageAlreadyConfigured) {
		t.Fatalf("replacing attached storage error = %v, want ErrStorageAlreadyConfigured", err)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatal(err)
	}
	if err := storageB.Close(); err != nil {
		t.Fatal(err)
	}
}
