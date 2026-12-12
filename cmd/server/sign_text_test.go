package main

import (
	"bytes"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSignTextUpdateRequiresNearbyPlayerAndBroadcastsSavedText(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 1, Y: 65, Z: 1}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	player := engine.AddPlayer("writer", [16]byte{}, sim.Vec3{X: 1.5, Y: 65, Z: 1.5})
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession), modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{
		ID: 1, server: server, state: protocol.StatePlay, playerID: player.ID,
		outbound: make(chan protocol.Packet, 4), done: make(chan struct{}),
	}
	server.sessions[session.ID] = session
	request := &protocol.SignTextUpdatePacket{X: pos.X, Y: pos.Y, Z: pos.Z, Lines: [4]string{"authorized", "世界"}}
	var framed bytes.Buffer
	if err := protocol.SendPacket(&framed, request); err != nil {
		t.Fatal(err)
	}
	raw, err := protocol.ReadRawPacket(&framed)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(raw); err != nil {
		t.Fatal(err)
	}
	got, err := engine.SignText(pos, false)
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != "authorized" || got[1] != "世界" {
		t.Fatalf("server stored unexpected text: %q", got)
	}
	if server.modifiedBlocks[pos] != engine.GetBlock(pos.X, pos.Y, pos.Z) {
		t.Fatal("edited sign was not added to the server's join synchronization snapshot")
	}
	select {
	case outbound := <-session.outbound:
		update, ok := outbound.(*protocol.SignTextUpdatePacket)
		if !ok || update.Lines != request.Lines || update.Back != request.Back {
			t.Fatalf("unexpected broadcast packet: %#v", outbound)
		}
	default:
		t.Fatal("server did not broadcast sign text")
	}

	tooFar := *request
	tooFar.Lines[0] = "should not be applied"
	farBytes := new(bytes.Buffer)
	if err := protocol.SendPacket(farBytes, &tooFar); err != nil {
		t.Fatal(err)
	}
	farRaw, err := protocol.ReadRawPacket(farBytes)
	if err != nil {
		t.Fatal(err)
	}
	engine.MovePlayer(player.ID, sim.Vec3{X: 100, Y: 65, Z: 100}, 0, 0, true)
	if err := session.handlePacket(farRaw); err != nil {
		t.Fatal(err)
	}
	got, err = engine.SignText(pos, false)
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != "authorized" {
		t.Fatalf("out-of-range update was accepted: %q", got[0])
	}
}
