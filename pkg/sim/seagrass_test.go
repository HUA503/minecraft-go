package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSeagrassRequiresWaterAndDropsItself(t *testing.T) {
	for _, waterID := range []int32{8, 9} {
		engine := NewEngine()
		player := engine.AddPlayer("seagrass-test", [16]byte{byte(waterID)}, Vec3{X: 8.5, Y: 64, Z: 8.5})
		pos := world.BlockPos{X: 0, Y: 64, Z: 0}
		if engine.PlaceBlock(player.ID, pos, inventory.ItemSeagrass) {
			t.Fatal("seagrass placed in air without water")
		}
		engine.SetBlock(pos.X, pos.Y, pos.Z, waterID)
		if !engine.PlaceBlock(player.ID, pos, inventory.ItemSeagrass) {
			t.Fatalf("seagrass did not replace water state %d", waterID)
		}
		if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ItemSeagrass {
			t.Fatalf("placed seagrass state = %d, want %d", got, inventory.ItemSeagrass)
		}
		if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemSeagrass {
			t.Fatalf("breaking seagrass dropped %d, want %d", got, inventory.ItemSeagrass)
		}
		if got := engine.GetBlock(pos.X, pos.Y, pos.Z); !inventory.IsWaterBlock(got) {
			t.Fatalf("breaking seagrass left state %d, want source water", got)
		}
	}
}
