package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestTridentHitPulsesTargetAndPowersLampButNotWire(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.ItemTarget)
	chunk.SetBlock(8, 64, 9, 123)
	chunk.SetBlock(9, 64, 8, inventory.RedstoneWireBlockState(0, [4]int{}))
	engine.LoadChunk(world.ChunkPos{}, chunk)

	engine.SpawnTridentProjectile(1, inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, Vec3{X: 6.5, Y: 64.5, Z: 8.5}, Vec3{X: 3}, false)
	engine.Tick()
	power, ok := inventory.TargetStatePower(engine.GetBlock(8, 64, 8))
	if !ok || power < 1 || power > 15 {
		t.Fatalf("target hit state=(%d,%t), want power 1..15", power, ok)
	}
	if got := engine.GetBlock(8, 64, 9); got != 124 {
		t.Fatalf("target did not power adjacent lamp, got state %d", got)
	}
	if wirePower, _, ok := inventory.RedstoneWireStateProperties(engine.GetBlock(9, 64, 8)); !ok || wirePower != 0 {
		t.Fatalf("target directly powered adjacent wire: power=%d state=%t", wirePower, ok)
	}
	for tick := 0; tick < 19; tick++ {
		engine.Tick()
	}
	if got, _ := inventory.TargetStatePower(engine.GetBlock(8, 64, 8)); got == 0 {
		t.Fatal("target pulse expired before 20 game ticks")
	}
	engine.Tick()
	if got, ok := inventory.TargetStatePower(engine.GetBlock(8, 64, 8)); !ok || got != 0 {
		t.Fatalf("target did not reset after 20 game ticks: power=%d state=%t", got, ok)
	}
	if got := engine.GetBlock(8, 64, 9); got != 123 {
		t.Fatalf("lamp remained powered after target pulse: state %d", got)
	}
}
