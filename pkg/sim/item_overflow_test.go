package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBreakBlockSpawnsDropWhenInventoryIsFull(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("full-inventory-miner", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	for index := range player.Inventory.Slots {
		player.Inventory.Slots[index] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 64}
	}
	pos := world.BlockPos{X: 2, Y: 64, Z: 2}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemStone) {
		t.Fatal("failed to place stone test block")
	}

	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemCobblestone {
		t.Fatalf("BreakBlock returned item %d, want cobblestone", got)
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemAir {
		t.Fatalf("broken block state = %d, want air", got)
	}

	engine.mu.RLock()
	defer engine.mu.RUnlock()
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemCobblestone && drop.Count == 1 {
			return
		}
	}
	t.Fatal("mined cobblestone was lost instead of spawning when inventory was full")
}
