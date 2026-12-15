package main

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestBellBodySwingsWhileBracketStaysFixed(t *testing.T) {
	now := time.Unix(100, 0)
	pos := world.BlockPos{X: 8, Y: 64, Z: -3}
	state := inventory.BellBlockState(inventory.BellFacingNorth, inventory.BellAttachmentFloor, false)
	swings := []bellSwing{{position: pos, started: now}}
	x, y, z, animated := animateBellBodyPoint(8.5, 64.5, -2.25, state, swings, now.Add(50*time.Millisecond))
	if !animated || math.Abs(x-8.5)+math.Abs(y-64.5)+math.Abs(z+2.25) < 1e-4 {
		t.Fatalf("bell body did not visibly swing: position=(%.4f,%.4f,%.4f), animated=%v", x, y, z, animated)
	}
	bracketX, bracketY, bracketZ, bracketAnimated := animateBellBodyPoint(8.5, 64.75, -2.5, state, swings, now.Add(50*time.Millisecond))
	if bracketAnimated || bracketX != 8.5 || bracketY != 64.75 || bracketZ != -2.5 {
		t.Fatalf("bell bracket moved with body: position=(%.2f,%.2f,%.2f), animated=%v", bracketX, bracketY, bracketZ, bracketAnimated)
	}
}

func TestBellSwingSnapshotExpiresAndSupportsConcurrentEvents(t *testing.T) {
	client := &Client{}
	pos := world.BlockPos{X: 1, Y: 64, Z: 2}
	client.startBellSwing(pos)
	if got := client.bellSwingSnapshot(time.Now()); len(got) != 1 || got[0].position != pos {
		t.Fatalf("active bell swing snapshot=%+v", got)
	}
	if got := client.bellSwingSnapshot(time.Now().Add(bellSwingDuration)); len(got) != 0 {
		t.Fatalf("expired bell swing remained active: %+v", got)
	}
	var workers sync.WaitGroup
	for i := 0; i < 4; i++ {
		workers.Add(1)
		go func(offset int32) {
			defer workers.Done()
			for n := int32(0); n < 100; n++ {
				client.startBellSwing(world.BlockPos{X: offset + n, Y: 64, Z: 2})
				client.bellSwingSnapshot(time.Now())
			}
		}(int32(i) * 100)
	}
	workers.Wait()
}
