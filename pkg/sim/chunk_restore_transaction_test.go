package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChunkEntityRestorePanicIsReturnedAsLoadError(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	key := FurnaceKey{Dimension: 0, Position: pos}
	engine.mobMu.Lock()
	engine.mu.Lock()
	err := engine.runChunkRestoreTransactionLocked(0, pos.ToChunkPos(), func() error {
		engine.campfires[key] = &inventory.CampfireBlockEntity{}
		panic("injected restore panic")
	})
	engine.mu.Unlock()
	engine.mobMu.Unlock()
	if err == nil {
		t.Fatal("restore panic unexpectedly succeeded")
	}
	if got := len(engine.campfires); got != 0 {
		t.Fatalf("restore panic left runtime state behind: %d campfires", got)
	}
}
