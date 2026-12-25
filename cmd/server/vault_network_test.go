package main

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestVaultBlockEntityPacketValidatesAndBroadcastsOrderedState(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	state := inventory.VaultBlockState(inventory.VaultFacingEast, false, inventory.VaultStateUnlocking)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("could not place test vault")
	}
	player := engine.AddPlayer("vault-user", [16]byte{1, 2, 3}, sim.Vec3{X: 8.5, Y: 64.5, Z: 8.5})
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession)}
	session := &ClientSession{ID: 1, server: server, state: protocol.StatePlay, playerID: player.ID, outbound: make(chan protocol.Packet, 4), done: make(chan struct{})}
	peer := &ClientSession{ID: 2, server: server, state: protocol.StatePlay, playerID: player.ID + 1, outbound: make(chan protocol.Packet, 4), done: make(chan struct{})}
	server.sessions[session.ID] = session
	server.sessions[peer.ID] = peer

	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:vault"})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	claim := &nbt.IntArrayTag{Value: []int32{
		int32(binary.BigEndian.Uint32(player.UUID[0:4])),
		int32(binary.BigEndian.Uint32(player.UUID[4:8])),
		int32(binary.BigEndian.Uint32(player.UUID[8:12])),
		int32(binary.BigEndian.Uint32(player.UUID[12:16])),
	}}
	entity.Put("rewarded_players", &nbt.ListTag{ElementType: nbt.TagIntArray, Elements: []nbt.Tag{claim}})
	item := nbt.NewCompound()
	item.Put("id", &nbt.StringTag{Value: "minecraft:diamond"})
	item.Put("count", &nbt.IntTag{Value: 2})
	entity.Put("items_to_eject", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{item}})
	entity.Put("state_updating_resumes_at", &nbt.LongTag{Value: 5000})
	payload, err := nbt.Marshal("", entity)
	if err != nil {
		t.Fatal(err)
	}
	forged := nbt.NewCompound()
	for name, tag := range entity.Value {
		forged.Put(name, tag)
	}
	forged.Put("rewarded_players", &nbt.ListTag{ElementType: nbt.TagIntArray})
	forgedPayload, err := nbt.Marshal("", forged)
	if err != nil {
		t.Fatal(err)
	}
	var forgedFrame bytes.Buffer
	if err := protocol.SendPacket(&forgedFrame, &protocol.VaultBlockEntityPacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockEntity: forgedPayload}); err != nil {
		t.Fatal(err)
	}
	forgedRaw, err := protocol.ReadRawPacket(&forgedFrame)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(forgedRaw); err != nil {
		t.Fatal(err)
	}
	if _, ok := engine.VaultBlockEntitySnapshot(pos); ok {
		t.Fatal("server accepted vault state without the session player's claim")
	}
	var framed bytes.Buffer
	request := &protocol.VaultBlockEntityPacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockEntity: payload}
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
	if _, ok := engine.VaultBlockEntitySnapshot(pos); !ok {
		t.Fatal("server did not persist the validated vault snapshot")
	}
	for _, recipient := range []*ClientSession{session, peer} {
		first := <-recipient.outbound
		block, ok := first.(*protocol.BlockUpdatePacket)
		if !ok || block.BlockID != state || block.X != pos.X || block.Y != pos.Y || block.Z != pos.Z {
			t.Fatalf("first packet to session %d = %#v; want vault block state", recipient.ID, first)
		}
		second := <-recipient.outbound
		vault, ok := second.(*protocol.VaultBlockEntityPacket)
		if !ok || vault.X != pos.X || vault.Y != pos.Y || vault.Z != pos.Z {
			t.Fatalf("second packet to session %d = %#v; want vault entity snapshot", recipient.ID, second)
		}
	}
}
