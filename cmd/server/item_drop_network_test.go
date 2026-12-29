package main

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestDropIntentUsesAuthoritativeStackBroadcastsOnceAndSnapshotsInventory(t *testing.T) {
	engine := sim.NewEngine()
	p := engine.AddPlayer("drop-wire", [16]byte{8}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 5}
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession)}
	session := &ClientSession{ID: 1, server: server, state: protocol.StatePlay, playerID: p.ID, outbound: make(chan protocol.Packet, 8), done: make(chan struct{})}
	server.sessions[1] = session
	intent := &protocol.DropHeldItemIntentPacket{Sequence: 1, Count: 1}
	var payload bytes.Buffer
	if err := intent.Encode(&payload); err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: intent.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatal(err)
	}
	if p.Inventory.Slots[0].Count != 4 || len(engine.GetItemDrops()) != 1 {
		t.Fatalf("after first intent inventory=%+v drops=%+v", p.Inventory.Slots[0], engine.GetItemDrops())
	}
	first, second := <-session.outbound, <-session.outbound
	update, ok := first.(*protocol.ItemDropUpdatePacket)
	if !ok || update.ID != engine.GetItemDrops()[0].ID || len(update.Data) == 0 {
		t.Fatalf("first response = %#v", first)
	}
	snapshot, ok := second.(*protocol.PlayerInventorySnapshotPacket)
	if !ok || snapshot.Sequence != 1 {
		t.Fatalf("second response = %#v", second)
	}

	// Replaying the same sequence must return state without dropping again.
	if err := session.handlePacket(&protocol.RawPacket{ID: intent.PacketID(), Data: payload.Bytes()}); err != nil {
		t.Fatal(err)
	}
	if p.Inventory.Slots[0].Count != 4 || len(engine.GetItemDrops()) != 1 {
		t.Fatalf("duplicate sequence mutated state: inventory=%+v drops=%d", p.Inventory.Slots[0], len(engine.GetItemDrops()))
	}
	if _, ok := (<-session.outbound).(*protocol.PlayerInventorySnapshotPacket); !ok {
		t.Fatal("duplicate sequence should only return inventory snapshot")
	}
}

func TestDropRequestDoesNotDeadlockWhenOutboundQueueIsFull(t *testing.T) {
	engine := sim.NewEngine()
	p := engine.AddPlayer("drop-slow-client", [16]byte{10}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 2}
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession)}
	session := &ClientSession{
		ID: 2, conn: serverConn, server: server, state: protocol.StatePlay, playerID: p.ID,
		outbound: make(chan protocol.Packet, 1), done: make(chan struct{}),
	}
	session.outbound <- &protocol.PlayerInventorySnapshotPacket{}
	server.sessions[session.ID] = session
	intent := &protocol.DropHeldItemIntentPacket{Sequence: 1, Count: 1}
	done := make(chan error, 1)
	go func() { done <- session.handleDropHeldItem(intent) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("drop request deadlocked while disconnecting a full-queue client")
	}
	session.Close()
}

func TestPickupInventorySnapshotIncludesServerPickupAndCursor(t *testing.T) {
	engine := sim.NewEngine()
	p := engine.AddPlayer("pickup-wire", [16]byte{12}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}
	server := &Server{simEngine: engine}
	session := &ClientSession{
		server: server, state: protocol.StatePlay, playerID: p.ID,
		outbound: make(chan protocol.Packet, 1), done: make(chan struct{}),
		inventorySequence: 7,
		cursorItem:        inventory.ItemStack{ItemID: inventory.ItemEmerald, Count: 2},
	}
	if err := session.sendCurrentInventorySnapshot(); err != nil {
		t.Fatal(err)
	}
	packet, ok := (<-session.outbound).(*protocol.PlayerInventorySnapshotPacket)
	if !ok || packet.Sequence != 7 {
		t.Fatalf("pickup snapshot packet = %#v", packet)
	}
	saved, err := world.DecodePlayerSaveData(packet.Data)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Inventory) != 2 || saved.Inventory[0].ItemID != inventory.ItemDiamond || saved.Inventory[0].Count != 3 ||
		saved.Inventory[1].Slot != -107 || saved.Inventory[1].ItemID != inventory.ItemEmerald || saved.Inventory[1].Count != 2 {
		t.Fatalf("snapshot inventory = %+v", saved.Inventory)
	}
}

func TestPickupEventSendsInventorySnapshotToOwningClient(t *testing.T) {
	engine := sim.NewEngine()
	p := engine.AddPlayer("pickup-event", [16]byte{13}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession)}
	session := &ClientSession{
		ID: 5, server: server, state: protocol.StatePlay, playerID: p.ID,
		outbound: make(chan protocol.Packet, 1), done: make(chan struct{}),
	}
	server.sessions[session.ID] = session
	finished := make(chan struct{})
	go func() {
		server.broadcastLoop()
		close(finished)
	}()
	engine.Events <- sim.WorldEvent{Type: "item_pickup", PlayerID: p.ID, BlockID: inventory.ItemDiamond}
	select {
	case packet := <-session.outbound:
		if _, ok := packet.(*protocol.PlayerInventorySnapshotPacket); !ok {
			t.Fatalf("pickup event packet = %#v", packet)
		}
	case <-time.After(time.Second):
		t.Fatal("pickup event did not send an inventory snapshot")
	}
	close(engine.Events)
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("broadcast loop did not stop after event channel closed")
	}
}

func TestItemDropReplicationSendsSnapshotsAndRemovals(t *testing.T) {
	engine := sim.NewEngine()
	engine.SpawnItemDrop(inventory.ItemDiamond, 2, sim.Vec3{X: 4, Y: 65, Z: 4}, sim.Vec3{})
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession)}
	session := &ClientSession{
		ID: 6, server: server, state: protocol.StatePlay,
		outbound: make(chan protocol.Packet, 4), done: make(chan struct{}),
	}
	server.sessions[session.ID] = session
	previous := server.replicateItemDrops(nil)
	if len(previous) != 1 {
		t.Fatalf("replicated drop state count = %d, want 1", len(previous))
	}
	spawn, ok := (<-session.outbound).(*protocol.ItemDropUpdatePacket)
	if !ok || spawn.Remove || spawn.ID != engine.GetItemDrops()[0].ID {
		t.Fatalf("spawn update = %#v", spawn)
	}
	previous = server.replicateItemDrops(previous)
	if len(previous) != 1 {
		t.Fatalf("replicated drop state changed unexpectedly: %d", len(previous))
	}
	for len(session.outbound) > 0 {
		<-session.outbound
	}
	dropID := engine.GetItemDrops()[0].ID
	engine.RemoveItemDrop(dropID)
	if next := server.replicateItemDrops(previous); len(next) != 0 {
		t.Fatalf("removed drop remains replicated: %d", len(next))
	}
	remove, ok := (<-session.outbound).(*protocol.ItemDropUpdatePacket)
	if !ok || !remove.Remove || remove.ID != dropID {
		t.Fatalf("remove update = %#v", remove)
	}
}

func TestDropIntentRejectsMalformedCountWithoutMutation(t *testing.T) {
	engine := sim.NewEngine()
	p := engine.AddPlayer("drop-invalid", [16]byte{9}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}
	session := &ClientSession{server: &Server{simEngine: engine}, state: protocol.StatePlay, playerID: p.ID}
	var payload bytes.Buffer
	_ = payload.WriteByte(0)
	_ = payload.WriteByte(0)
	_ = payload.WriteByte(0)
	_ = payload.WriteByte(1)
	_ = payload.WriteByte(2)
	err := session.handlePacket(&protocol.RawPacket{ID: 0x37, Data: payload.Bytes()})
	if err == nil || p.Inventory.Slots[0].Count != 3 || len(engine.GetItemDrops()) != 0 {
		t.Fatalf("invalid request err=%v inv=%+v drops=%d", err, p.Inventory.Slots[0], len(engine.GetItemDrops()))
	}
}
