package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestTallFlowerPlacementAndPairedBreaking(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("tall-flower-test", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	if player == nil {
		t.Fatal("failed to add player")
	}
	base := world.BlockPos{X: 0, Y: 64, Z: 0}
	engine.SetBlock(base.X, base.Y-1, base.Z, inventory.ItemGrass)
	flower := inventory.FirstTallFlower
	upper, _ := inventory.TallFlowerBlockState(flower, true)
	if !engine.PlaceBlock(player.ID, base, flower) {
		t.Fatal("placing tall flower on grass failed")
	}
	if got := engine.GetBlock(base.X, base.Y, base.Z); got != flower {
		t.Fatalf("lower half = %d, want %d", got, flower)
	}
	if got := engine.GetBlock(base.X, base.Y+1, base.Z); got != upper {
		t.Fatalf("upper half = %d, want %d", got, upper)
	}
	if got := engine.BreakBlock(player.ID, world.BlockPos{X: base.X, Y: base.Y + 1, Z: base.Z}); got != flower {
		t.Fatalf("breaking upper half dropped %d, want item %d", got, flower)
	}
	if engine.GetBlock(base.X, base.Y, base.Z) != 0 || engine.GetBlock(base.X, base.Y+1, base.Z) != 0 {
		t.Fatal("breaking one half left the other half in the world")
	}
}

func TestPitcherPodGrowsIntoTallPlantAndWaitsForHeadroom(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("pitcher-gardener", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	plant := world.BlockPos{X: 8, Y: 64, Z: 8}
	upper := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7))
	engine.SetBlock(upper.X, upper.Y, upper.Z, inventory.ItemStone)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemPitcherPod, Count: 1}
	if !engine.PlantCrop(player.ID, soil, inventory.CropPitcher) {
		t.Fatal("pitcher pod did not plant on farmland")
	}
	engine.mu.Lock()
	for i := 0; i < 10000; i++ {
		state := engine.getBlockLocked(plant.X, plant.Y, plant.Z)
		if _, age, ok := inventory.CropStateProperties(state); ok && age == inventory.CropMaxAge(inventory.CropPitcher) {
			break
		}
		engine.randomTickCropLocked(plant, state)
	}
	state := engine.getBlockLocked(plant.X, plant.Y, plant.Z)
	_, age, ok := inventory.CropStateProperties(state)
	engine.mu.Unlock()
	if !ok || age != inventory.CropMaxAge(inventory.CropPitcher) {
		t.Fatalf("blocked pitcher crop state=%d age=%d valid=%v, want mature crop awaiting headroom", state, age, ok)
	}
	if got := player.Inventory.Slots[0].Count; got != 0 {
		t.Fatalf("planting retained pitcher pod count %d", got)
	}

	engine.SetBlock(upper.X, upper.Y, upper.Z, inventory.ItemAir)
	engine.mu.Lock()
	engine.randomTickCropLocked(plant, engine.getBlockLocked(plant.X, plant.Y, plant.Z))
	upperState, _ := inventory.TallFlowerBlockState(inventory.ItemPitcherPlant, true)
	lowerGot := engine.getBlockLocked(plant.X, plant.Y, plant.Z)
	upperGot := engine.getBlockLocked(upper.X, upper.Y, upper.Z)
	engine.mu.Unlock()
	if lowerGot != inventory.ItemPitcherPlant || upperGot != upperState {
		t.Fatalf("mature pitcher did not form paired plant: lower=%d upper=%d want=%d/%d", lowerGot, upperGot, inventory.ItemPitcherPlant, upperState)
	}
	if got := engine.BreakBlock(player.ID, upper); got != inventory.ItemPitcherPlant {
		t.Fatalf("breaking pitcher upper half returned %d", got)
	}
	if engine.GetBlock(plant.X, plant.Y, plant.Z) != inventory.ItemAir || engine.GetBlock(upper.X, upper.Y, upper.Z) != inventory.ItemAir {
		t.Fatal("breaking pitcher left one half behind")
	}
}

func TestBreakingTallFlowerSupportRemovesBothHalves(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("tall-flower-support-test", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	base := world.BlockPos{X: 0, Y: 64, Z: 0}
	flower := inventory.FirstTallFlower
	upper, _ := inventory.TallFlowerBlockState(flower, true)
	engine.SetBlock(base.X, base.Y-1, base.Z, inventory.ItemGrass)
	engine.SetBlock(base.X, base.Y, base.Z, flower)
	engine.SetBlock(base.X, base.Y+1, base.Z, upper)

	engine.BreakBlock(player.ID, world.BlockPos{X: base.X, Y: base.Y - 1, Z: base.Z})
	if engine.GetBlock(base.X, base.Y, base.Z) != 0 || engine.GetBlock(base.X, base.Y+1, base.Z) != 0 {
		t.Fatal("breaking support left a tall flower half in the world")
	}
	count := 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == flower {
			count += stack.Count
		}
	}
	if count != 1 {
		t.Fatalf("support break yielded %d tall flower items, want 1", count)
	}
}

func TestTallGrassAndLargeFernPlacementAndShearsDrops(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemTallGrass, inventory.ItemLargeFern} {
		engine := NewEngine()
		player := engine.AddPlayer("double-grass", [16]byte{byte(itemID)}, Vec3{X: 8.5, Y: 64, Z: 8.5})
		base := world.BlockPos{X: 0, Y: 64, Z: 0}
		engine.SetBlock(base.X, base.Y-1, base.Z, inventory.ItemGrass)
		upper, ok := inventory.TallFlowerBlockState(itemID, true)
		if !ok || !engine.PlaceBlock(player.ID, base, itemID) {
			t.Fatalf("placing double grass item %d failed", itemID)
		}
		if engine.GetBlock(base.X, base.Y, base.Z) != itemID || engine.GetBlock(base.X, base.Y+1, base.Z) != upper {
			t.Fatalf("double grass %d did not create its lower and upper states", itemID)
		}
		if _, harvested := engine.BreakBlockWithTool(player.ID, world.BlockPos{X: base.X, Y: base.Y + 1, Z: base.Z}, inventory.ItemShears); !harvested {
			t.Fatalf("breaking upper half of double grass %d with shears failed", itemID)
		}
		if engine.GetBlock(base.X, base.Y, base.Z) != 0 || engine.GetBlock(base.X, base.Y+1, base.Z) != 0 {
			t.Fatalf("breaking double grass %d left one half behind", itemID)
		}
		drops := engine.GetItemDrops()
		found := false
		for _, drop := range drops {
			if drop.ItemID == itemID && drop.Count == 1 {
				found = true
			}
		}
		if !found {
			t.Fatalf("shears did not return double grass item %d: %+v", itemID, drops)
		}
	}
}

func TestTallGrassBreakWithoutShearsOnlyDropsSeeds(t *testing.T) {
	for _, itemID := range []int32{inventory.ItemTallGrass, inventory.ItemLargeFern} {
		engine := NewEngine()
		engine.randomTickState = randomStateForNextValueRemainder(0, 8)
		player := engine.AddPlayer("double-grass-hand", [16]byte{byte(itemID)}, Vec3{X: 8, Y: 64, Z: 8})
		base := world.BlockPos{X: 0, Y: 64, Z: 0}
		upper, _ := inventory.TallFlowerBlockState(itemID, true)
		engine.SetBlock(base.X, base.Y-1, base.Z, inventory.ItemGrass)
		engine.SetBlock(base.X, base.Y, base.Z, itemID)
		engine.SetBlock(base.X, base.Y+1, base.Z, upper)
		if _, harvested := engine.BreakBlockWithTool(player.ID, base, inventory.ItemAir); !harvested {
			t.Fatalf("breaking double grass %d by hand failed", itemID)
		}
		for _, drop := range engine.GetItemDrops() {
			if drop.ItemID != 295 || drop.Count != 1 {
				t.Fatalf("hand-breaking double grass %d produced non-vanilla drop %+v", itemID, drop)
			}
		}
	}
}

func randomStateForNextValueRemainder(want, modulus uint64) uint64 {
	for seed := uint64(1); ; seed++ {
		x := seed
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%modulus == want {
			return seed
		}
	}
}
