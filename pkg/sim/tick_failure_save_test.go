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
	if err := engine.UnloadChunk(position); !errors.Is(err, ErrSimulationTickPanicked) {
		t.Fatalf("UnloadChunk error = %v, want ErrSimulationTickPanicked", err)
	}
	if engine.World[position] != loaded || !loaded.IsDirty {
		t.Fatal("failed simulation lost its resident dirty chunk")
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

func TestTickFailureDuringChunkWriteRetainsLiveState(t *testing.T) {
	for _, unload := range []bool{false, true} {
		engine := NewEngine()
		storage, err := world.NewSaveManager(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer engine.CloseStorage()
		if err := engine.SetStorage(storage); err != nil {
			t.Fatal(err)
		}
		engine.SetBlock(2, 65, 3, 1)
		cp := world.ChunkPos{}
		live := engine.World[cp]
		write := func(_ *world.SaveManager, snapshot *world.Chunk) error {
			if live == snapshot || snapshot.GetBlock(2, 65, 3) != 1 {
				t.Fatal("expected a complete detached snapshot")
			}
			engine.mobMu.Lock()
			engine.tickFailed.Store(true)
			engine.mobMu.Unlock()
			return nil
		}
		if unload {
			err = engine.unloadChunkInDimensionWithWriter(0, cp, write)
		} else {
			err = engine.saveAllWithChunkWriter(write)
		}
		if !errors.Is(err, ErrSimulationTickPanicked) || engine.World[cp] != live || !live.IsDirty || len(engine.unloadingChunks) != 0 {
			t.Fatalf("unload=%t lost dirty state or ignored tick failure, err=%v", unload, err)
		}
	}
}
