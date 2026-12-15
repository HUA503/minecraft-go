package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChiseledBookshelfHitMapsAllSixSlots(t *testing.T) {
	pos := world.BlockPos{X: 10, Y: 20, Z: 30}
	tests := []struct {
		name   string
		facing int
		face   world.BlockPos
		hit    sim.Vec3
		want   int
	}{
		{"north upper-left", 0, world.BlockPos{Z: -1}, sim.Vec3{X: 10.8, Y: 20.8, Z: 30}, 0},
		{"north upper-right", 0, world.BlockPos{Z: -1}, sim.Vec3{X: 10.1, Y: 20.8, Z: 30}, 2},
		{"north lower-middle", 0, world.BlockPos{Z: -1}, sim.Vec3{X: 10.5, Y: 20.2, Z: 30}, 4},
		{"east upper-left", 1, world.BlockPos{X: 1}, sim.Vec3{X: 11, Y: 20.8, Z: 30.8}, 0},
		{"south upper-left", 2, world.BlockPos{Z: 1}, sim.Vec3{X: 10.1, Y: 20.8, Z: 31}, 0},
		{"west lower-right", 3, world.BlockPos{X: -1}, sim.Vec3{X: 10, Y: 20.2, Z: 30.8}, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := chiseledBookshelfSlotAtHit(pos, tt.face, tt.hit, tt.facing)
			if !ok || got != tt.want {
				t.Fatalf("slot=%d valid=%t, want %d true", got, ok, tt.want)
			}
		})
	}
	if _, ok := chiseledBookshelfSlotAtHit(pos, world.BlockPos{X: -1}, sim.Vec3{}, 0); ok {
		t.Fatal("accepted a side face as the bookshelf front")
	}
}
