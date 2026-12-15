package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBellRingBroadcastIncludesTriggeringPlayer(t *testing.T) {
	server := &Server{}
	sender := &ClientSession{ID: 1, state: protocol.StatePlay, playerID: 41, outbound: make(chan protocol.Packet, 1), done: make(chan struct{})}
	peer := &ClientSession{ID: 2, state: protocol.StatePlay, playerID: 42, outbound: make(chan protocol.Packet, 1), done: make(chan struct{})}
	pos := world.BlockPos{X: 12, Y: 68, Z: -4}
	server.broadcastBellRing(sim.WorldEvent{Type: "bell_ring", PlayerID: sender.playerID, BlockPos: pos}, []*ClientSession{sender, peer})

	for _, session := range []*ClientSession{sender, peer} {
		t.Run(string(rune('0'+session.ID)), func(t *testing.T) {
			select {
			case packet := <-session.outbound:
				bell, ok := packet.(*protocol.BellRingPacket)
				if !ok || bell.X != pos.X || bell.Y != pos.Y || bell.Z != pos.Z {
					t.Fatalf("bell broadcast packet=%#v, want bell at %v", packet, pos)
				}
			default:
				t.Fatal("ringing client did not receive the bell event")
			}
		})
	}
}
