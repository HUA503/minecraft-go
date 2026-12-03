package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestAmethystBudPlacementRequiresSupportAndRetainsWater(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemBuddingAmethyst)
	chunk.SetBlock(9, 65, 8, inventory.ItemStone)
	chunk.SetBlock(9, 64, 8, inventory.FluidBlockState(false, 0))
	engine.LoadChunk(world.ChunkPos{}, chunk)

	upState, _ := inventory.AmethystBudPlacementState(inventory.ItemSmallAmethystBud, 0, 1, 0, false)
	if !engine.PlaceBlock(0, world.BlockPos{X: 8, Y: 64, Z: 8}, upState) {
		t.Fatal("amethyst bud failed to attach to budding amethyst")
	}
	if _, facing, waterlogged, ok := inventory.AmethystBudStateProperties(engine.GetBlock(8, 64, 8)); !ok || facing != inventory.AmethystBudUp || waterlogged {
		t.Fatalf("floor bud state facing=%d waterlogged=%t valid=%t", facing, waterlogged, ok)
	}
	downState, _ := inventory.AmethystBudPlacementState(inventory.ItemAmethystCluster, 0, -1, 0, false)
	if !engine.PlaceBlock(0, world.BlockPos{X: 9, Y: 64, Z: 8}, downState) {
		t.Fatal("amethyst cluster failed to attach to side support")
	}
	if _, facing, waterlogged, ok := inventory.AmethystBudStateProperties(engine.GetBlock(9, 64, 8)); !ok || facing != inventory.AmethystBudDown || !waterlogged {
		t.Fatalf("waterlogged cluster state facing=%d waterlogged=%t valid=%t", facing, waterlogged, ok)
	}
	unsupported, _ := inventory.AmethystBudPlacementState(inventory.ItemLargeAmethystBud, 1, 0, 0, false)
	if engine.PlaceBlock(0, world.BlockPos{X: 12, Y: 64, Z: 8}, unsupported) {
		t.Fatal("amethyst bud attached without a solid support")
	}
}

func TestBuddingAmethystGrowsBudThroughAllStagesOnSelectedFace(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 64, 8, inventory.ItemBuddingAmethyst)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	for _, want := range []int32{
		inventory.ItemSmallAmethystBud,
		inventory.ItemMediumAmethystBud,
		inventory.ItemLargeAmethystBud,
		inventory.ItemAmethystCluster,
	} {
		engine.randomTickState = seedForBuddingAmethystGrowth(inventory.AmethystBudUp)
		engine.mu.Lock()
		grew := engine.randomTickBuddingAmethystLocked(pos)
		engine.mu.Unlock()
		state := engine.GetBlock(8, 65, 8)
		itemID, facing, waterlogged, ok := inventory.AmethystBudStateProperties(state)
		if !grew || !ok || itemID != want || facing != inventory.AmethystBudUp || waterlogged {
			t.Fatalf("growth to %d: grew=%t state=(%d,%d,%t,%t)", want, grew, itemID, facing, waterlogged, ok)
		}
	}
	engine.randomTickState = seedForBuddingAmethystGrowth(inventory.AmethystBudUp)
	engine.mu.Lock()
	grew := engine.randomTickBuddingAmethystLocked(pos)
	engine.mu.Unlock()
	if grew {
		t.Fatal("amethyst cluster grew past its final stage")
	}
}

func TestBreakingBudSupportRemovesBudAndDropsClusterShards(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	support := world.BlockPos{X: 8, Y: 63, Z: 8}
	chunk.SetBlock(support.X, support.Y, support.Z, inventory.ItemStone)
	clusterPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	cluster, _ := inventory.AmethystBudPlacementState(inventory.ItemAmethystCluster, 0, 1, 0, false)
	chunk.SetBlock(clusterPos.X, clusterPos.Y, clusterPos.Z, cluster)
	chunk.SetBlock(9, 63, 8, inventory.ItemStone)
	waterloggedPos := world.BlockPos{X: 9, Y: 64, Z: 8}
	waterlogged, _ := inventory.AmethystBudPlacementState(inventory.ItemSmallAmethystBud, 0, 1, 0, true)
	chunk.SetBlock(waterloggedPos.X, waterloggedPos.Y, waterloggedPos.Z, waterlogged)
	engine.LoadChunk(world.ChunkPos{}, chunk)

	if !engine.SetBlockChecked(support.X, support.Y, support.Z, 0) {
		t.Fatal("failed to remove cluster support")
	}
	drops := engine.removeUnsupportedAmethystBuds(support)
	if len(drops) != 1 || drops[0].itemID != inventory.ItemAmethystShard || drops[0].count != 4 || drops[0].pos != clusterPos {
		t.Fatalf("unsupported cluster drops = %+v, want four shards at %v", drops, clusterPos)
	}
	if got := engine.GetBlock(clusterPos.X, clusterPos.Y, clusterPos.Z); got != 0 {
		t.Fatalf("unsupported cluster state = %d, want air", got)
	}
	if !engine.SetBlockChecked(9, 63, 8, 0) {
		t.Fatal("failed to remove waterlogged bud support")
	}
	if drops := engine.removeUnsupportedAmethystBuds(world.BlockPos{X: 9, Y: 63, Z: 8}); len(drops) != 0 {
		t.Fatalf("unsupported small bud drops = %+v, want no drops", drops)
	}
	if got := engine.GetBlock(waterloggedPos.X, waterloggedPos.Y, waterloggedPos.Z); !inventory.IsWaterBlock(got) {
		t.Fatalf("unsupported waterlogged bud left state %d, want water", got)
	}
}

func seedForBuddingAmethystGrowth(want inventory.AmethystBudFacing) uint64 {
	engine := NewEngine()
	for seed := uint64(1); ; seed++ {
		engine.randomTickState = seed
		if engine.nextRandomTickValueLocked()%5 == 0 && inventory.AmethystBudFacing(engine.nextRandomTickValueLocked()%6) == want {
			return seed
		}
	}
}
