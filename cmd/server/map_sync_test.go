package main

import (
	"bytes"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestMapBannerIntentUsesHeldMapAndBroadcastsAuthoritativeSnapshot(t *testing.T) {
	engine := sim.NewEngine()
	mapData, err := engine.CreateMap(0, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	pos := world.BlockPos{X: 2, Y: 65, Z: 3}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ColoredBannerBlockState(inventory.FirstColoredBannerItem+14, 0, false, 0))
	player := engine.AddPlayer("map-user", [16]byte{8}, sim.Vec3{X: 2.5, Y: 65, Z: 3.5})
	stack, ok := inventory.FilledMapStack(mapData.ID)
	if !ok {
		t.Fatal("could not create filled map stack")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = stack
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession)}
	session := &ClientSession{ID: 4, server: server, state: protocol.StatePlay, playerID: player.ID, outbound: make(chan protocol.Packet, 4), done: make(chan struct{})}
	server.sessions[session.ID] = session
	intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: protocol.BlockUseMapBannerMarker}
	var payload bytes.Buffer
	if err := protocol.SendPacket(&payload, intent); err != nil {
		t.Fatal(err)
	}
	raw, err := protocol.ReadRawPacket(&payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(raw); err != nil {
		t.Fatal(err)
	}
	updated, exists, err := engine.MapSnapshot(mapData.ID)
	if err != nil || !exists || len(updated.Banners) != 1 || updated.Banners[0].Color != "red" || updated.Banners[0].X != pos.X {
		t.Fatalf("authoritative marker snapshot=%+v exists=%t err=%v", updated, exists, err)
	}
	packet, ok := (<-session.outbound).(*protocol.MapDataUpdatePacket)
	if !ok || packet.ID != mapData.ID || len(packet.Banners) != 1 || packet.Banners[0].Color != "red" {
		t.Fatalf("unexpected map update broadcast: %#v", packet)
	}
}
