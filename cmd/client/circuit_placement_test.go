package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLocalClientPlacesComparatorAndRepeaterOnTopFaces(t *testing.T) {
	for _, test := range []struct {
		name   string
		itemID int32
	}{
		{name: "comparator", itemID: inventory.ItemComparator},
		{name: "repeater", itemID: inventory.ItemRepeater},
	} {
		for _, direction := range []struct {
			name       string
			yaw        float64
			wantFacing int
		}{
			{name: "south", yaw: 0, wantFacing: 2},
			{name: "east", yaw: 90, wantFacing: 1},
			{name: "north", yaw: 180, wantFacing: 0},
			{name: "west", yaw: 270, wantFacing: 3},
		} {
			t.Run(test.name+"/"+direction.name, func(t *testing.T) {
				engine := sim.NewEngine()
				chunk := world.NewChunk(world.ChunkPos{})
				chunk.SetBlock(0, 64, 0, inventory.ItemStone)
				engine.LoadGeneratedChunk(chunk.Pos, chunk)
				loadClientTestChunkNeighborhood(engine)

				player := engine.AddPlayer("circuit-top-placement-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
				player.Inventory.Slots[0] = inventory.ItemStack{ItemID: test.itemID, Count: 1}
				camera := render.NewCamera(.5, 66, .5)
				camera.Pitch = -70
				camera.Yaw = direction.yaw
				client := &Client{isLocal: true, engine: engine, player: player, camera: camera, hasTarget: true}

				if !client.PlaceBlockInFront() {
					t.Fatal("placement ray failed to place circuit on the support block's top face")
				}
				state := engine.GetBlockIfLoaded(0, 65, 0)
				if test.itemID == inventory.ItemComparator {
					facing, subtract, powered, output, ok := inventory.ComparatorStateProperties(state)
					if !ok || facing != direction.wantFacing || subtract || powered || output != 0 {
						t.Fatalf("placed comparator state=(%d,%v,%v,%d,%v), want facing=%d default state", facing, subtract, powered, output, ok, direction.wantFacing)
					}
				} else {
					facing, delay, locked, powered, ok := inventory.RepeaterStateProperties(state)
					if !ok || facing != direction.wantFacing || delay != 1 || locked || powered {
						t.Fatalf("placed repeater state=(%d,%d,%v,%v,%v), want facing=%d default state", facing, delay, locked, powered, ok, direction.wantFacing)
					}
				}
				if got := player.Inventory.Slots[0].Count; got != 0 {
					t.Fatalf("remaining circuit stack=%d, want 0", got)
				}
				if got := engine.GetBlockIfLoaded(0, 64, 0); got != inventory.ItemStone {
					t.Fatalf("support block changed to %d", got)
				}
			})
		}
	}
}

func TestLocalClientRejectsComparatorAndRepeaterOnSideFaces(t *testing.T) {
	for _, test := range []struct {
		name   string
		itemID int32
	}{
		{name: "comparator", itemID: inventory.ItemComparator},
		{name: "repeater", itemID: inventory.ItemRepeater},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := sim.NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			chunk.SetBlock(0, 64, 2, inventory.ItemStone)
			engine.LoadGeneratedChunk(chunk.Pos, chunk)
			loadClientTestChunkNeighborhood(engine)

			player := engine.AddPlayer("circuit-side-placement-test", [16]byte{}, sim.Vec3{X: 12, Y: 64, Z: 12})
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: test.itemID, Count: 1}
			client := &Client{
				isLocal: true, engine: engine, player: player,
				camera: render.NewCamera(.5, 64.5, 0), hasTarget: true,
			}

			if client.PlaceBlockInFront() {
				t.Fatal("circuit placement succeeded against a side face")
			}
			if got := engine.GetBlockIfLoaded(0, 64, 1); got != 0 {
				t.Fatalf("side-adjacent block after rejected placement=%d, want air", got)
			}
			if got := player.Inventory.Slots[0].Count; got != 1 {
				t.Fatalf("remaining circuit stack=%d, want 1", got)
			}
		})
	}
}
