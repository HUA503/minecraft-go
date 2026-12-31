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

func TestPickCreativeCatalogItemQueuesServerIntent(t *testing.T) {
	client := &Client{
		conn:             &net.TCPConn{},
		networkSendQueue: make(chan protocol.Packet, 1),
		networkSendStop:  make(chan struct{}),
	}
	item := inventory.CreativeItem{ID: inventory.ItemPowderSnowBucket}
	if !client.pickCreativeCatalogItem(item, 1) {
		t.Fatal("creative catalog pick was not accepted locally")
	}
	if client.cursorItem != (inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}) {
		t.Fatalf("predicted cursor = %+v, want powder snow bucket", client.cursorItem)
	}
	if client.creativePickSeq != 1 {
		t.Fatalf("pending creative pick sequence = %d, want 1", client.creativePickSeq)
	}
	select {
	case packet := <-client.networkSendQueue:
		intent, ok := packet.(*protocol.CreativeCatalogPickIntentPacket)
		if !ok || intent.Sequence != 1 || intent.ItemID != inventory.ItemPowderSnowBucket || intent.Button != 1 {
			t.Fatalf("queued packet = %#v, want creative powder snow bucket pick", packet)
		}
	default:
		t.Fatal("creative catalog pick did not queue a server intent")
	}
}

func TestShiftPickCreativeCatalogItemAddsInventoryAndQueuesIntent(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("creative-shift-pick", [16]byte{91}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.GameMode = 1
	client := &Client{
		engine: engine, player: player, conn: &net.TCPConn{},
		networkSendQueue: make(chan protocol.Packet, 1), networkSendStop: make(chan struct{}),
	}
	if !client.pickCreativeCatalogItem(inventory.CreativeItem{ID: inventory.ItemDirt}, 1, true) {
		t.Fatal("shift creative catalog pick was not accepted")
	}
	if !client.cursorItem.IsEmpty() {
		t.Fatalf("shift pick changed cursor: %+v", client.cursorItem)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 64}) {
		t.Fatalf("shift pick inventory slot 0 = %+v, want dirt x64", got)
	}
	packet := <-client.networkSendQueue
	intent, ok := packet.(*protocol.CreativeCatalogPickIntentPacket)
	if !ok || !intent.Shift || intent.ItemID != inventory.ItemDirt || intent.Button != 1 {
		t.Fatalf("queued packet = %#v, want shift dirt pick", packet)
	}
}

func TestCreativeInventorySlotClicksQueueServerActionsAndPredict(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("creative-slot-click", [16]byte{67}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.GameMode = 1
	client := &Client{
		showInventoryGUI: true,
		engine:           engine,
		player:           player,
		cursorItem:       inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1},
		conn:             &net.TCPConn{},
		networkSendQueue: make(chan protocol.Packet, 2),
		networkSendStop:  make(chan struct{}),
	}
	if !client.clickPlayerInventorySlot(0, 1, false) {
		t.Fatal("left click into empty creative hotbar slot failed")
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}) || !client.cursorItem.IsEmpty() {
		t.Fatalf("creative left click result: slot0=%+v cursor=%+v", got, client.cursorItem)
	}
	packet := <-client.networkSendQueue
	intent, ok := packet.(*protocol.InventoryClickIntentPacket)
	if !ok || intent.Sequence != 1 || intent.Slot != 0 || intent.Button != 1 || intent.Shift {
		t.Fatalf("queued creative inventory click = %#v", packet)
	}

	client.cursorItem = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 64}
	if !client.clickPlayerInventorySlot(1, 2, false) {
		t.Fatal("right click to split creative stack failed")
	}
	if got := player.Inventory.Slots[1]; got != (inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 1}) || client.cursorItem.Count != 63 {
		t.Fatalf("creative right click result: slot1=%+v cursor=%+v", got, client.cursorItem)
	}
	packet = <-client.networkSendQueue
	intent, ok = packet.(*protocol.InventoryClickIntentPacket)
	if !ok || intent.Sequence != 2 || intent.Slot != 1 || intent.Button != 2 || intent.Shift {
		t.Fatalf("queued creative split click = %#v", packet)
	}
}

func TestCreativePickSnapshotDoesNotOverwriteLaterLocalInventoryChanges(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("creative-pick-snapshot", [16]byte{66}, sim.Vec3{X: 12.5, Y: 72, Z: -4.5})
	player.GameMode = 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 3}
	predicted := inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
	client := &Client{
		engine: engine, player: player,
		cursorItem:      inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2},
		creativePickSeq: 1, creativePickCursor: predicted,
		networkInventoryUpdates: make(chan protocol.PlayerInventorySnapshotPacket, 1),
	}
	saved := &world.PlayerSaveData{
		Health: 20, Air: 300, Hunger: 20, Saturation: 5, GameMode: 1,
		Inventory: []world.SavedItemStack{
			{Slot: 0, ItemID: inventory.ItemStone, Count: 12},
			{Slot: -107, ItemID: inventory.ItemPowderSnowBucket, Count: 1},
		},
	}
	data, err := world.EncodePlayerSaveData(saved)
	if err != nil {
		t.Fatalf("encode creative pick snapshot: %v", err)
	}
	client.networkInventoryUpdates <- protocol.PlayerInventorySnapshotPacket{Sequence: 1, Data: data}
	client.applyNetworkInventorySnapshots()
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemDirt, Count: 3}) {
		t.Fatalf("server pick snapshot overwrote later local slot change: %+v", got)
	}
	if got := client.cursorItem; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2}) {
		t.Fatalf("server pick snapshot overwrote later local cursor change: %+v", got)
	}
	if client.creativePickSeq != 0 {
		t.Fatalf("pending creative pick was not cleared: %d", client.creativePickSeq)
	}
}
