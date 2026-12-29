package main

import (
	"net"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestOnlineDropHeldItemRequestsServerWithoutLocalPrediction(t *testing.T) {
	engine := sim.NewEngine()
	p := engine.AddPlayer("drop-client", [16]byte{10}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	p.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 5}
	client := &Client{engine: engine, player: p, conn: &net.TCPConn{}, networkSendQueue: make(chan protocol.Packet, 1), networkSendStop: make(chan struct{})}
	client.DropHeldItem(true)
	packet := <-client.networkSendQueue
	intent, ok := packet.(*protocol.DropHeldItemIntentPacket)
	if !ok || intent.Sequence != 1 || intent.Count != 0 {
		t.Fatalf("queued packet = %#v", packet)
	}
	if p.Inventory.Slots[0].Count != 5 || len(engine.GetItemDrops()) != 0 {
		t.Fatalf("online drop predicted locally: inventory=%+v drops=%+v", p.Inventory.Slots[0], engine.GetItemDrops())
	}
}

func TestServerDropUpdateReplicaCannotBePickedUpLocally(t *testing.T) {
	engine := sim.NewEngine()
	p := engine.AddPlayer("drop-client-replica", [16]byte{11}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	drop := sim.ItemDrop{ID: 77, ItemID: inventory.ItemDiamond, Count: 2, Position: sim.Vec3{X: 8.5, Y: 65, Z: 8.5}}
	data, err := sim.EncodeItemDropSnapshot(drop)
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{engine: engine, player: p, networkItemDropUpdates: make(chan protocol.ItemDropUpdatePacket, 1), serverDropIDs: make(map[int32]int32)}
	client.networkItemDropUpdates <- protocol.ItemDropUpdatePacket{ID: 77, Data: data}
	client.applyNetworkItemDropUpdates()
	engine.Tick()
	if !p.Inventory.Slots[0].IsEmpty() {
		t.Fatalf("client locally picked up server drop: %+v", p.Inventory.Slots[0])
	}
	if drops := engine.GetItemDrops(); len(drops) != 1 || !drops[0].RemoteReplica {
		t.Fatalf("server replica not retained/marked: %+v", drops)
	}
}

func TestServerDropReplicaAppliesCorrectionsAndRemoval(t *testing.T) {
	engine := sim.NewEngine()
	engine.AddPlayer("drop-client-correction", [16]byte{14}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	client := &Client{
		engine: engine, networkItemDropUpdates: make(chan protocol.ItemDropUpdatePacket, 3),
		serverDropIDs: make(map[int32]int32),
	}
	initial := sim.ItemDrop{ID: 91, ItemID: inventory.ItemDiamond, Count: 2, Position: sim.Vec3{X: 2, Y: 64, Z: 3}}
	data, err := sim.EncodeItemDropSnapshot(initial)
	if err != nil {
		t.Fatal(err)
	}
	client.networkItemDropUpdates <- protocol.ItemDropUpdatePacket{ID: initial.ID, Data: data}
	client.applyNetworkItemDropUpdates()
	localID, exists := client.serverDropIDs[initial.ID]
	if !exists {
		t.Fatal("server item ID was not mapped to a local replica")
	}
	corrected := initial
	corrected.Position = sim.Vec3{X: 9, Y: 66, Z: 7}
	corrected.Count = 1
	data, err = sim.EncodeItemDropSnapshot(corrected)
	if err != nil {
		t.Fatal(err)
	}
	client.networkItemDropUpdates <- protocol.ItemDropUpdatePacket{ID: corrected.ID, Data: data}
	client.applyNetworkItemDropUpdates()
	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ID != localID || !drops[0].RemoteReplica || drops[0].Count != 1 || drops[0].Position != corrected.Position {
		t.Fatalf("corrected item replica = %+v", drops)
	}
	client.networkItemDropUpdates <- protocol.ItemDropUpdatePacket{ID: initial.ID, Remove: true}
	client.applyNetworkItemDropUpdates()
	if len(engine.GetItemDrops()) != 0 {
		t.Fatalf("removed server item replica remains: %+v", engine.GetItemDrops())
	}
	if _, exists := client.serverDropIDs[initial.ID]; exists {
		t.Fatal("server item ID mapping survived removal")
	}
}
