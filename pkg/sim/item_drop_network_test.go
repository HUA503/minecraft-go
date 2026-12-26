package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestDropSelectedItemAtomicallyCreatesOneOrFullStack(t *testing.T) {
	engine := NewEngine()
	p := engine.AddPlayer("drop-authority", [16]byte{5}, Vec3{X: 2, Y: 65, Z: 2})
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 5}
	drop, ok := engine.DropSelectedItem(p.ID, false, Vec3{X: 2, Y: 66, Z: 2}, Vec3{Y: .2}, 1.2)
	if !ok || drop.Count != 1 || drop.ItemID != inventory.ItemDiamond || p.Inventory.Slots[0].Count != 4 {
		t.Fatalf("single drop=%+v ok=%v remaining=%+v", drop, ok, p.Inventory.Slots[0])
	}
	drop, ok = engine.DropSelectedItem(p.ID, true, Vec3{X: 2, Y: 66, Z: 2}, Vec3{Y: .2}, 1.2)
	if !ok || drop.Count != 4 || !p.Inventory.Slots[0].IsEmpty() {
		t.Fatalf("full-stack drop=%+v ok=%v remaining=%+v", drop, ok, p.Inventory.Slots[0])
	}
	if len(engine.GetItemDrops()) != 2 {
		t.Fatalf("item drops=%d, want 2", len(engine.GetItemDrops()))
	}
}

func TestItemDropSnapshotRoundTripPreservesStackAndAvoidsLocalIDCollision(t *testing.T) {
	engine := NewEngine()
	local := engine.SpawnItemDrop(inventory.ItemStone, 1, Vec3{X: 1, Y: 64, Z: 1}, Vec3{})
	remote := ItemDrop{ID: 1, ItemID: inventory.ItemDiamond, Count: 3, Position: Vec3{X: 2, Y: 65, Z: 2}, Velocity: Vec3{X: .1}, PickupDelay: 1.2}
	data, err := EncodeItemDropSnapshot(remote)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeItemDropSnapshot(data)
	if err != nil {
		t.Fatal(err)
	}
	localID, ok := engine.ApplyRemoteItemDropSnapshot(decoded)
	if !ok || localID == local.ID || engine.ItemDrops[local.ID].ItemID != inventory.ItemStone || engine.ItemDrops[localID].ItemID != inventory.ItemDiamond {
		t.Fatalf("local collision mapping id=%d drops=%+v", localID, engine.GetItemDrops())
	}
}

func TestRemoteItemDropReplicaDoesNotPickupIntoClientInventory(t *testing.T) {
	engine := NewEngine()
	p := engine.AddPlayer("remote-drop-replica", [16]byte{6}, Vec3{X: 4.5, Y: 65, Z: 4.5})
	remote := ItemDrop{ID: 900, ItemID: inventory.ItemDiamond, Count: 2, Position: Vec3{X: 4.5, Y: 65, Z: 4.5}}
	if _, ok := engine.ApplyRemoteItemDropSnapshot(remote); !ok {
		t.Fatal("apply remote drop failed")
	}
	engine.Tick()
	if !p.Inventory.Slots[0].IsEmpty() {
		t.Fatalf("client locally picked up server-owned replica: %+v", p.Inventory.Slots[0])
	}
	drops := engine.GetItemDrops()
	if len(drops) != 1 || !drops[0].RemoteReplica {
		t.Fatalf("remote replica missing or unmarked: %+v", drops)
	}
}
