package sim

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestCorruptStoredChunkCannotBeReplacedByRuntimeMutation(t *testing.T) {
	worldDir := t.TempDir()
	regionDir := filepath.Join(worldDir, "region")
	if err := os.MkdirAll(regionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	regionPath := filepath.Join(regionDir, "r.0.0.mca")
	original := make([]byte, 8192)
	// Chunk (0,0) points at a payload sector that is beyond the file.
	copy(original[:4], []byte{0, 0, 2, 1})
	if err := os.WriteFile(regionPath, original, 0o600); err != nil {
		t.Fatal(err)
	}

	storage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	cp := world.ChunkPos{X: 0, Z: 0}
	if engine.SetBlockChecked(1, 64, 1, inventory.ItemStone) {
		t.Fatal("block mutation succeeded in an unreadable stored chunk")
	}
	engine.LoadChunkInDimension(0, cp, world.NewChunk(cp))
	if chunk, err := engine.GetChunkInDimensionWithError(0, cp); err == nil || chunk != nil {
		t.Fatalf("corrupt chunk lookup returned (%v, %v), want nil plus read error", chunk, err)
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save after rejected mutation: %v", err)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatal(err)
	}

	after, err := os.ReadFile(regionPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, original) {
		t.Fatal("runtime mutation or save replaced the corrupt region data")
	}
}
