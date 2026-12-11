package sim

import (
	"errors"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSaveAllRefusesToPersistWorldAfterTickPanic(t *testing.T) {
	dir := t.TempDir()
	storage, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	position := world.ChunkPos{}
	baseline := world.NewChunk(position)
	baseline.SetBlock(0, 0, 0, 1)
	if err := storage.SaveChunk(baseline); err != nil {
		t.Fatalf("write baseline chunk: %v", err)
	}

	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	loaded, err := storage.LoadChunk(position)
	if err != nil {
		t.Fatal(err)
	}
	engine.LoadGeneratedChunkInDimension(0, position, loaded)
	if !engine.SetBlockChecked(1, 0, 0, 2) {
		t.Fatal("failed to create an unsaved world edit")
	}
	engine.tickFailed.Store(true) // Tick records this before releasing its locks during panic unwinding.
	if err := engine.SaveAll(); !errors.Is(err, ErrSimulationTickPanicked) {
		t.Fatalf("SaveAll error = %v, want ErrSimulationTickPanicked", err)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatalf("close failed engine storage: %v", err)
	}

	reopened, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved, err := reopened.LoadChunk(position)
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.GetBlock(0, 0, 0); got != 1 {
		t.Fatalf("baseline saved block = %d, want 1", got)
	}
	if got := saved.GetBlock(1, 0, 0); got != 0 {
		t.Fatalf("failed-tick unsaved block edit reached disk: got %d", got)
	}
}
