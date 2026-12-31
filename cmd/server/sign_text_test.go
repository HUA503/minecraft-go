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

func TestSignGlowIntentIsAuthoritativeAndReplicated(t *testing.T) {
	engine := sim.NewEngine()
	pos := world.BlockPos{X: 1, Y: 65, Z: 1}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.SignBlockState(inventory.FirstSignItem, 0, 0, false, false))
	player := engine.AddPlayer("glower", [16]byte{9}, sim.Vec3{X: 1.5, Y: 65, Z: 1.5})
	glowInk, ok := inventory.ItemIDByRegistryName("minecraft:glow_ink_sac")
	if !ok {
		t.Fatal("glow ink sac item missing")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: glowInk, Count: 2}
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession), modifiedBlocks: make(map[world.BlockPos]int32)}
	session := &ClientSession{ID: 1, server: server, state: protocol.StatePlay, playerID: player.ID, outbound: make(chan protocol.Packet, 4), done: make(chan struct{})}
	server.sessions[session.ID] = session
	intent := &protocol.BlockUseIntentPacket{X: pos.X, Y: pos.Y, Z: pos.Z, Action: protocol.BlockUseSignGlowInk, Face: 1}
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
	snapshots, err := engine.SignSnapshotsInChunks(0, []world.ChunkPos{pos.ToChunkPos()})
	if err != nil || len(snapshots) != 1 || !snapshots[0].BackGlowing {
		t.Fatalf("sign was not lit: snapshots=%+v err=%v", snapshots, err)
	}
	if got := player.Inventory.Slots[player.Inventory.SelectedHotbar].Count; got != 1 {
		t.Fatalf("glow ink count=%d want 1", got)
	}
	if got := server.modifiedBlocks[pos]; got != engine.GetBlock(pos.X, pos.Y, pos.Z) {
		t.Fatal("sign block was not included in world sync snapshot")
	}
	if packet, ok := (<-session.outbound).(*protocol.SignGlowUpdatePacket); !ok || packet.PlayerID != player.ID || !packet.Back || !packet.Glowing {
		t.Fatalf("unexpected sign glow broadcast: %#v", packet)
	}
	if packet, ok := (<-session.outbound).(*protocol.PlayerInventorySnapshotPacket); !ok {
		t.Fatalf("missing inventory correction packet: %#v", packet)
	}
}
