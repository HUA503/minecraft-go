package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestSessionAppliesValidatedHeldItemChange(t *testing.T) {
	engine := sim.NewEngine()
	player := engine.AddPlayer("held-slot", [16]byte{1}, sim.Vec3{X: 0, Y: 64, Z: 0})
	session := &ClientSession{
		server: &Server{simEngine: engine}, state: protocol.StatePlay, playerID: player.ID,
		outbound: make(chan protocol.Packet, 1), done: make(chan struct{}),
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x2D, Data: []byte{6}}); err != nil {
		t.Fatalf("handle held slot packet: %v", err)
	}
	if player.Inventory.SelectedHotbar != 6 {
		t.Fatalf("selected hotbar = %d, want 6", player.Inventory.SelectedHotbar)
	}
	if err := session.handlePacket(&protocol.RawPacket{ID: 0x2D, Data: []byte{9}}); err == nil {
		t.Fatal("server accepted out-of-range held slot")
	}
	if player.Inventory.SelectedHotbar != 6 {
		t.Fatalf("invalid held slot changed selection to %d", player.Inventory.SelectedHotbar)
	}
}
