package main

import (
	"net"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/protocol"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestMultiplayerPowderSnowBucketUsesServerIntentAndPredictsLocally(t *testing.T) {
	engine := sim.NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemStone) {
		t.Fatal("place clicked stone failed")
	}
	player := engine.AddPlayer("powder-snow-network", [16]byte{41}, sim.Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
	client := &Client{
		isLocal: false, engine: engine, player: player, conn: &net.TCPConn{}, hasTarget: true,
		targetedPos: pos, targetedFace: world.BlockPos{Y: 1},
		networkSendQueue: make(chan protocol.Packet, 1), networkSendStop: make(chan struct{}),
		meshWorkerStopped: true,
	}

	client.UpdateRightClick(true, 1.0/60)
	if got := engine.GetBlock(pos.X, pos.Y+1, pos.Z); got != inventory.ItemPowderSnow {
		t.Fatalf("locally predicted powder-snow block = %d, want %d", got, inventory.ItemPowderSnow)
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatalf("locally predicted bucket stack = %+v, want empty bucket", got)
	}
	select {
	case packet := <-client.networkSendQueue:
		intent, ok := packet.(*protocol.BlockUseIntentPacket)
		if !ok || intent.Action != protocol.BlockUsePowderSnowBucket || intent.X != pos.X || intent.Y != pos.Y || intent.Z != pos.Z || intent.FaceY != 1 {
			t.Fatalf("queued packet = %#v, want powder-snow use intent at clicked face", packet)
		}
	default:
		t.Fatal("multiplayer powder-snow use did not send a server intent")
	}
}
