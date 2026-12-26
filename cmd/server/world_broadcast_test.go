package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBlockBroadcastRecordsEveryChangedPositionForJoinSync(t *testing.T) {
	engine := sim.NewEngine()
	server := &Server{simEngine: engine, sessions: make(map[int32]*ClientSession), modifiedBlocks: make(map[world.BlockPos]int32)}
	done := make(chan struct{})
	go func() {
		server.broadcastLoop()
		close(done)
	}()
	first := world.BlockPos{X: 3, Y: 64, Z: 3}
	second := world.BlockPos{X: 3, Y: 65, Z: 3}
	engine.Events <- sim.WorldEvent{Type: "block_update", BlockPos: first, BlockID: 5}
	engine.Events <- sim.WorldEvent{Type: "block_update", BlockPos: second, BlockID: 0}
	close(engine.Events)
	<-done
	if server.modifiedBlocks[first] != 5 {
		t.Fatalf("first changed state = %d, want 5", server.modifiedBlocks[first])
	}
	if state, ok := server.modifiedBlocks[second]; !ok || state != 0 {
		t.Fatalf("second changed state = %d present=%v, want explicit air", state, ok)
	}
}
