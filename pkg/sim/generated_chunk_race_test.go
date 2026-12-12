package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLateGenerationCannotReplaceDiskLoadedChunk(t *testing.T) {
	tests := []struct {
		name  string
		seed  func(*world.Chunk)
		edit  bool
		check func(*testing.T, *world.Chunk)
	}{
		{
			name: "edited stored chunk",
			seed: func(chunk *world.Chunk) {
				chunk.SetBlock(16, 64, 0, 1)
			},
			edit: true,
			check: func(t *testing.T, chunk *world.Chunk) {
				if got := chunk.GetBlock(16, 64, 0); got != 1 {
					t.Errorf("stored block = %d, want 1", got)
				}
				if got := chunk.GetBlock(17, 64, 0); got != 42 {
					t.Errorf("post-load edit = %d, want 42", got)
				}
				if got := chunk.GetBlock(18, 64, 0); got != 0 {
					t.Errorf("generation-only block = %d, want 0", got)
				}
			},
		},
		{
			name: "empty stored chunk",
			seed: func(*world.Chunk) {},
			check: func(t *testing.T, chunk *world.Chunk) {
				if got := chunk.GetBlock(16, 64, 0); got != 0 {
					t.Errorf("generation-only block in stored empty chunk = %d, want 0", got)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			position := world.ChunkPos{X: 1, Z: 0}
			storage, err := world.NewSaveManager(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			engine := NewEngine()
			if err := engine.SetStorage(storage); err != nil {
				_ = storage.Close()
				t.Fatal(err)
			}
			defer engine.CloseStorage()

			seed := world.NewChunk(position)
			test.seed(seed)
			if err := storage.SaveChunk(seed); err != nil {
				t.Fatal(err)
			}
			loaded, err := engine.GetChunkInDimensionWithError(0, position)
			if err != nil || loaded == nil {
				t.Fatalf("load stored chunk = %v, %v", loaded, err)
			}
			if !loaded.LoadedFromStorage {
				t.Fatal("disk-loaded chunk did not retain storage provenance")
			}
			if test.edit {
				loaded.SetBlock(17, 64, 0, 42)
			}

			late := world.NewChunk(position)
			late.SetBlock(16, 64, 0, 99)
			late.SetBlock(18, 64, 0, 7)
			engine.LoadGeneratedChunkInDimension(0, position, late)

			got := engine.GetChunkInDimension(0, position)
			if got != loaded {
				t.Fatal("late generation replaced a chunk loaded from storage")
			}
			test.check(t, got)
		})
	}
}

func TestStaleGenerationCannotReplaceCleanPersistedChunk(t *testing.T) {
	engine := NewEngine()
	position := world.ChunkPos{X: 3, Z: -2}
	loaded := world.NewChunk(position)
	loaded.SetBlock(49, 70, -31, 42)
	loaded.IsDirty = false
	loaded.ModifiedBlocks = nil // Legacy/persisted chunks may not carry this project extension.
	engine.LoadGeneratedChunkInDimension(0, position, loaded)

	staleGeneration := world.NewChunk(position)
	staleGeneration.SetBlock(49, 70, -31, 1)
	staleGeneration.SetBlock(50, 70, -31, 1)
	engine.LoadGeneratedChunkInDimension(0, position, staleGeneration)

	if got := engine.GetBlockIfLoaded(49, 70, -31); got != 42 {
		t.Fatalf("stale generation replaced persisted state with %d, want 42", got)
	}
	if got := engine.GetBlockIfLoaded(50, 70, -31); got != 0 {
		t.Fatalf("stale generation added block %d to authoritative chunk", got)
	}
	if engine.World[position] != loaded {
		t.Fatal("stale generation replaced the already-installed chunk pointer")
	}
}

func TestRegenerationMergeRetainsOpaqueNBTAndBiomes(t *testing.T) {
	engine := NewEngine()
	position := world.ChunkPos{X: 2, Z: 1}
	installed := world.NewChunk(position)
	installed.SetBlock(33, 64, 17, 42)
	installed.SetBiome(33, 64, 17, 9)
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:chest"})
	entity.Put("x", &nbt.IntTag{Value: 33})
	entity.Put("y", &nbt.IntTag{Value: 64})
	entity.Put("z", &nbt.IntTag{Value: 17})
	entity.Put("CustomName", &nbt.StringTag{Value: "preserve me"})
	if err := installed.SetBlockEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatal(err)
	}
	engine.LoadGeneratedChunkInDimension(0, position, installed)

	candidate := world.NewChunk(position)
	candidate.SetBlock(33, 64, 17, 1)
	engine.LoadGeneratedChunkInDimension(0, position, candidate)

	got := engine.World[position]
	if got == installed {
		t.Fatal("dirty chunk with tracked edits should merge onto regenerated terrain")
	}
	if state := got.GetBlock(33, 64, 17); state != 42 {
		t.Fatalf("merged block state=%d, want 42", state)
	}
	if biome := got.GetBiome(33, 64, 17); biome != 9 {
		t.Fatalf("merged biome=%d, want 9", biome)
	}
	entities, err := got.BlockEntities()
	if err != nil || len(entities) != 1 {
		t.Fatalf("merged block entities=%v, error=%v", entities, err)
	}
	name, ok := entities[0].Get("CustomName").(*nbt.StringTag)
	if !ok || name.Value != "preserve me" {
		t.Fatalf("merged opaque block entity name=%v", entities[0].Get("CustomName"))
	}
}
