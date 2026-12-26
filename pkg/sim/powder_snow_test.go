package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestPlayerUsesPowderSnowBucket(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("powder-snow-bucket", [16]byte{}, Vec3{X: 8.5, Y: 66, Z: 8.5})
	clicked := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(clicked.X, clicked.Y, clicked.Z, inventory.ItemStone) {
		t.Fatal("place support block")
	}
	slot := player.Inventory.SelectedHotbar
	player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}

	placed, used := engine.UsePowderSnowBucket(player.ID, clicked, world.BlockPos{Y: 1})
	if !used || placed != (world.BlockPos{X: 8, Y: 65, Z: 8}) || engine.GetBlock(placed.X, placed.Y, placed.Z) != inventory.ItemPowderSnow {
		t.Fatalf("powder snow placement=(%+v,%v), state=%d", placed, used, engine.GetBlock(placed.X, placed.Y, placed.Z))
	}
	if got := player.Inventory.Slots[slot]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatalf("filled bucket remainder=%+v", got)
	}

	player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 2}
	collected, used := engine.UsePowderSnowBucket(player.ID, placed, world.BlockPos{Y: 1})
	if !used || collected != placed || engine.GetBlock(placed.X, placed.Y, placed.Z) != inventory.ItemAir {
		t.Fatalf("powder snow collection=(%+v,%v), state=%d", collected, used, engine.GetBlock(placed.X, placed.Y, placed.Z))
	}
	if got := player.Inventory.Slots[slot]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatalf("remaining empty bucket stack=%+v", got)
	}
	foundFilledBucket := false
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemPowderSnowBucket && stack.Count == 1 {
			foundFilledBucket = true
			break
		}
	}
	if !foundFilledBucket {
		t.Fatal("powder snow bucket was not inserted into inventory")
	}
}

func TestPlayerPowderSnowBucketRejectsBlockedPlacement(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("powder-snow-bucket-blocked", [16]byte{}, Vec3{X: 8.5, Y: 66, Z: 8.5})
	clicked := world.BlockPos{X: 8, Y: 64, Z: 8}
	blocked := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(clicked.X, clicked.Y, clicked.Z, inventory.ItemStone)
	engine.SetBlock(blocked.X, blocked.Y, blocked.Z, inventory.ItemStone)
	slot := player.Inventory.SelectedHotbar
	player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
	if _, used := engine.UsePowderSnowBucket(player.ID, clicked, world.BlockPos{Y: 1}); used {
		t.Fatal("placed powder snow into a solid block")
	}
	if got := player.Inventory.Slots[slot]; got != (inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}) {
		t.Fatalf("blocked placement changed bucket: %+v", got)
	}
}
