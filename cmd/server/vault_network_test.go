package main

import (
	"bytes"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestServerRejectsClientVaultEntitySnapshots(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.VaultBlockState(inventory.VaultFacingEast, false, inventory.VaultStateInactive)) {
		t.Fatal("could not place test vault")
	}
	player := engine.AddPlayer("vault-user", [16]byte{1, 2, 3}, sim.Vec3{X: 8.5, Y: 64.5, Z: 8.5})
	server := &Server{simEngine: engine}
	session := &ClientSession{server: server, state: protocol.StatePlay, playerID: player.ID}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:vault"})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	payload, err := nbt.Marshal("", entity)
	if err != nil {
		t.Fatal(err)
	}
	var frame bytes.Buffer
	if err := protocol.SendPacket(&frame, &protocol.VaultBlockEntityPacket{X: pos.X, Y: pos.Y, Z: pos.Z, BlockEntity: payload}); err != nil {
		t.Fatal(err)
	}
	raw, err := protocol.ReadRawPacket(&frame)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.handlePacket(raw); err == nil {
		t.Fatal("server accepted client-originated vault block entity state")
	}
	if _, exists := engine.VaultBlockEntitySnapshot(pos); exists {
		t.Fatal("client-originated snapshot mutated the server vault")
	}
}

func TestContainerBroadcastSendsBlockStateBeforeEntity(t *testing.T) {
	server := &Server{sessions: make(map[int32]*ClientSession)}
	for id := int32(1); id <= 2; id++ {
		server.sessions[id] = &ClientSession{ID: id, server: server, state: protocol.StatePlay, outbound: make(chan protocol.Packet, 2), done: make(chan struct{})}
	}
	packet := &protocol.ContainerBlockEntityPacket{X: 3, Y: 64, Z: -5, BlockEntity: []byte{10, 0, 0, 0}}
	server.broadcastContainerBlockEntity(packet, inventory.ChiseledBookshelfBlockState(1, 1))
	for _, session := range server.sessions {
		first, second := <-session.outbound, <-session.outbound
		block, ok := first.(*protocol.BlockUpdatePacket)
		if !ok || block.BlockID != inventory.ChiseledBookshelfBlockState(1, 1) {
			t.Fatalf("first container broadcast packet = %#v, want bookshelf block state", first)
		}
		entity, ok := second.(*protocol.ContainerBlockEntityPacket)
		if !ok || entity != packet {
			t.Fatalf("second container broadcast packet = %#v, want entity snapshot", second)
		}
	}
}
