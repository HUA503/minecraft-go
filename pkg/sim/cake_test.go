package sim

import (
	"math"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestCakePlacementAndSevenSliceConsumption(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("cake-eater", [16]byte{21}, Vec3{X: 4.5, Y: 65, Z: 4.5})
	player.Hunger = 10
	player.Saturation = 0
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemCake, Count: 2}
	cakePos := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(8, 64, 8, inventory.ItemStone)

	if engine.PlaceBlock(player.ID, world.BlockPos{X: 9, Y: 65, Z: 8}, inventory.ItemCake) {
		t.Fatal("placed cake without a supporting block")
	}
	if !engine.PlaceBlock(player.ID, cakePos, inventory.ItemCake) {
		t.Fatal("failed to place cake on solid support")
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("cake stack after placement=%d, want 1", got)
	}
	if got := engine.GetBlockIfLoaded(cakePos.X, cakePos.Y, cakePos.Z); got != inventory.CakeBlockState(0) {
		t.Fatalf("placed cake state=%d, want full cake state %d", got, inventory.CakeBlockState(0))
	}

	player.Position = Vec3{X: 8.5, Y: 65, Z: 5}
	engine.SetBlock(8, 66, 6, inventory.ItemStone)
	if engine.EatCakeSlice(player.ID, cakePos) {
		t.Fatal("ate cake through a solid wall")
	}
	engine.SetBlock(8, 66, 6, inventory.ItemAir)

	for bites := 0; bites < 7; bites++ {
		if !engine.EatCakeSlice(player.ID, cakePos) {
			t.Fatalf("failed to eat cake slice %d", bites+1)
		}
		if want := inventory.CakeBlockState(bites + 1); bites < 6 {
			if got := engine.GetBlockIfLoaded(cakePos.X, cakePos.Y, cakePos.Z); got != want {
				t.Fatalf("after slice %d cake state=%d, want %d", bites+1, got, want)
			}
		}
	}
	if got := engine.GetBlockIfLoaded(cakePos.X, cakePos.Y, cakePos.Z); got != inventory.ItemAir {
		t.Fatalf("cake remained after seventh slice: state=%d", got)
	}
	if player.Hunger != 20 || math.Abs(float64(player.Saturation-2.8)) > 1e-5 {
		t.Fatalf("cake nutrition hunger=%d saturation=%.2f, want 20 and 2.8", player.Hunger, player.Saturation)
	}
	if engine.EatCakeSlice(player.ID, cakePos) {
		t.Fatal("ate a slice from an empty cake position")
	}
}

func TestCakeBiteStatePersistsThroughChunkSave(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.Close()
	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	chunkPos := world.ChunkPos{}
	engine.LoadGeneratedChunk(chunkPos, world.NewChunk(chunkPos))
	engine.SetBlock(4, 65, 4, inventory.CakeBlockState(4))
	if err := engine.SaveAll(); err != nil {
		t.Fatal(err)
	}
	if err := engine.UnloadChunk(chunkPos); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, chunkPos); err != nil {
		t.Fatal(err)
	}
	if got := engine.GetBlockIfLoaded(4, 65, 4); got != inventory.CakeBlockState(4) {
		t.Fatalf("reloaded cake state=%d, want bites=4 state=%d", got, inventory.CakeBlockState(4))
	}
}
