package main

import (
	"net"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSendPlayerInventoryClickQueuesIntent(t *testing.T) {
	client := &Client{
		showInventoryGUI: true,
		conn:             &net.TCPConn{},
		networkSendQueue: make(chan protocol.Packet, 1),
		networkSendStop:  make(chan struct{}),
	}
	client.sendPlayerInventoryClick(17, 2, true)
	select {
	case packet := <-client.networkSendQueue:
		intent, ok := packet.(*protocol.InventoryClickIntentPacket)
		if !ok || intent.Sequence != 1 || intent.Slot != 17 || intent.Button != 2 || !intent.Shift {
			t.Fatalf("queued inventory intent = %#v, want sequence=1 slot=17 right shift-click", packet)
		}
	default:
		t.Fatal("player inventory click did not queue a server intent")
	}
}

func TestApplyNetworkInventorySnapshotUpdatesInventoryAndCursorOnly(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("inventory-snapshot", [16]byte{51}, sim.Vec3{X: 12.5, Y: 72, Z: -4.5})
	client := &Client{
		engine: engine, player: player,
		networkInventoryUpdates: make(chan protocol.PlayerInventorySnapshotPacket, 2),
	}
	saved := &world.PlayerSaveData{
		Health: 20, Air: 300, Hunger: 20, Saturation: 5, SelectedHotbar: 2,
		Inventory: []world.SavedItemStack{
			{Slot: 2, ItemID: inventory.ItemDiamond, Count: 7},
			{Slot: world.PlayerOffhandInventorySlot, ItemID: inventory.ItemShield, Count: 1},
			{Slot: -107, ItemID: inventory.ItemApple, Count: 3},
		},
		Armor: []world.SavedItemStack{{Slot: 3, ItemID: inventory.ItemDiamondHelmet, Count: 1}},
	}
	data, err := world.EncodePlayerSaveData(saved)
	if err != nil {
		t.Fatalf("encode player inventory snapshot: %v", err)
	}
	client.networkInventoryUpdates <- protocol.PlayerInventorySnapshotPacket{Sequence: 4, Data: data}
	client.applyNetworkInventorySnapshots()

	if got := player.Inventory.Slots[2]; got.ItemID != inventory.ItemDiamond || got.Count != 7 {
		t.Fatalf("inventory slot 2 = %+v, want 7 diamonds", got)
	}
	if got := player.Inventory.Offhand; got.ItemID != inventory.ItemShield || got.Count != 1 {
		t.Fatalf("offhand = %+v, want shield", got)
	}
	if got := player.Inventory.Armor[3]; got.ItemID != inventory.ItemDiamondHelmet || got.Count != 1 {
		t.Fatalf("helmet = %+v, want diamond helmet", got)
	}
	if got := client.cursorItem; got.ItemID != inventory.ItemApple || got.Count != 3 {
		t.Fatalf("cursor = %+v, want 3 apples", got)
	}
	if player.Position != (sim.Vec3{X: 12.5, Y: 72, Z: -4.5}) {
		t.Fatalf("inventory correction changed player position: %+v", player.Position)
	}
}
