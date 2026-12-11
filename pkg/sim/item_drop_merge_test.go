package sim

import (
	"sort"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestTickMergesNearbyMatchingItemDrops(t *testing.T) {
	engine := NewEngine()
	first := engine.SpawnItemDropWithDelay(inventory.ItemDiamond, 30, Vec3{X: 4, Y: 80, Z: 4}, Vec3{}, 1)
	second := engine.SpawnItemDropWithDelay(inventory.ItemDiamond, 20, Vec3{X: 4.2, Y: 80, Z: 4}, Vec3{}, 0.2)
	if first == nil || second == nil {
		t.Fatal("failed to spawn matching item drops")
	}
	first.Age = 8
	second.Age = 2

	engine.Tick()

	drops := engine.GetItemDrops()
	if len(drops) != 1 {
		t.Fatalf("nearby matching drops = %+v, want one merged drop", drops)
	}
	if drops[0].ID != first.ID || drops[0].Count != 50 {
		t.Fatalf("merged drop = %+v, want ID %d and count 50", drops[0], first.ID)
	}
	if drops[0].Age > 2.1 || drops[0].PickupDelay < 0.9 {
		t.Fatalf("merge did not preserve the smaller age and larger pickup delay: %+v", drops[0])
	}
}

func TestTickDoesNotMergeWhenCombinedStackWouldExceedLimit(t *testing.T) {
	engine := NewEngine()
	engine.SpawnItemDrop(inventory.ItemDiamond, 60, Vec3{X: 4, Y: 80, Z: 4}, Vec3{})
	engine.SpawnItemDrop(inventory.ItemDiamond, 10, Vec3{X: 4.1, Y: 80, Z: 4}, Vec3{})

	engine.Tick()

	drops := engine.GetItemDrops()
	if len(drops) != 2 {
		t.Fatalf("oversized combined stack = %+v, want both original entities", drops)
	}
	total := 0
	counts := make([]int, 0, len(drops))
	for _, drop := range drops {
		total += drop.Count
		counts = append(counts, drop.Count)
	}
	if total != 70 {
		t.Fatalf("merged item count = %d, want 70", total)
	}
	sort.Ints(counts)
	if counts[0] != 10 || counts[1] != 60 {
		t.Fatalf("oversized combined counts = %v, want [10 60]", counts)
	}
}

func TestTickKeepsLargerStackAndUsesVanillaItemBoundsForMerge(t *testing.T) {
	engine := NewEngine()
	engine.SpawnItemDrop(inventory.ItemDiamond, 10, Vec3{X: 4, Y: 80, Z: 4}, Vec3{})
	larger := engine.SpawnItemDrop(inventory.ItemDiamond, 20, Vec3{X: 4.74, Y: 80.24, Z: 4}, Vec3{})
	if larger == nil {
		t.Fatal("failed to spawn larger stack")
	}

	engine.Tick()

	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ID != larger.ID || drops[0].Count != 30 {
		t.Fatalf("merge result = %+v, want larger stack ID %d with count 30", drops, larger.ID)
	}
}

func TestTickKeepsLaterEntityWhenMatchingStacksHaveEqualCounts(t *testing.T) {
	engine := NewEngine()
	engine.SpawnItemDrop(inventory.ItemDiamond, 10, Vec3{X: 4, Y: 80, Z: 4}, Vec3{})
	later := engine.SpawnItemDrop(inventory.ItemDiamond, 10, Vec3{X: 4.1, Y: 80, Z: 4}, Vec3{})
	if later == nil {
		t.Fatal("failed to spawn second matching stack")
	}

	engine.Tick()

	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ID != later.ID || drops[0].Count != 20 {
		t.Fatalf("equal-stack merge = %+v, want later entity ID %d with count 20", drops, later.ID)
	}
}

func TestTickDoesNotMergeItemsOutsideVanillaVerticalBounds(t *testing.T) {
	engine := NewEngine()
	engine.SpawnItemDrop(inventory.ItemDiamond, 10, Vec3{X: 4, Y: 80, Z: 4}, Vec3{})
	engine.SpawnItemDrop(inventory.ItemDiamond, 10, Vec3{X: 4, Y: 80.26, Z: 4}, Vec3{})

	engine.Tick()

	if drops := engine.GetItemDrops(); len(drops) != 2 {
		t.Fatalf("items separated vertically did merge: %+v", drops)
	}
}

func TestTickPreservesNeverPickupDelayAndExpiresAtFiveMinutes(t *testing.T) {
	engine := NewEngine()
	neverA := engine.SpawnItemDrop(inventory.ItemDiamond, 1, Vec3{X: 4, Y: 80, Z: 4}, Vec3{})
	neverB := engine.SpawnItemDrop(inventory.ItemDiamond, 1, Vec3{X: 4.1, Y: 80, Z: 4}, Vec3{})
	neverA.PickupDelay = itemDropNeverPickupDelay
	neverB.PickupDelay = itemDropNeverPickupDelay
	expiring := engine.SpawnItemDrop(inventory.ItemStone, 1, Vec3{X: 8, Y: 80, Z: 4}, Vec3{})
	expiring.Age = 299.95

	engine.Tick()

	drops := engine.GetItemDrops()
	if len(drops) != 2 {
		t.Fatalf("drops after never-pickup and expiry tick = %+v, want two never-pickup drops", drops)
	}
	for _, drop := range drops {
		if drop.ItemID != inventory.ItemDiamond || drop.PickupDelay != itemDropNeverPickupDelay {
			t.Errorf("never-pickup drop changed or expired: %+v", drop)
		}
	}
}

func TestTickDoesNotMergeDifferentStacksOrDistantDrops(t *testing.T) {
	engine := NewEngine()
	engine.SpawnItemDropStack(inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 4}, Vec3{X: 4, Y: 80, Z: 4}, Vec3{}, 0)
	engine.SpawnItemDropStack(inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 5, Damage: 1}, Vec3{X: 4.1, Y: 80, Z: 4}, Vec3{}, 0)
	engine.SpawnItemDrop(inventory.ItemStone, 3, Vec3{X: 4.2, Y: 80, Z: 4}, Vec3{})
	engine.SpawnItemDrop(inventory.ItemStone, 2, Vec3{X: 8, Y: 80, Z: 4}, Vec3{})

	engine.Tick()

	drops := engine.GetItemDrops()
	if len(drops) != 4 {
		t.Fatalf("incompatible or distant drops unexpectedly merged: %+v", drops)
	}
}

func TestMergedItemDropStackIsPersistedOnce(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()

	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	engine.SpawnItemDrop(inventory.ItemDiamond, 30, Vec3{X: 4, Y: 80, Z: 4}, Vec3{})
	engine.SpawnItemDrop(inventory.ItemDiamond, 20, Vec3{X: 4.2, Y: 80, Z: 4}, Vec3{})
	engine.Tick()
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save merged item drops: %v", err)
	}

	saved, err := storage.LoadChunk(chunk.Pos)
	if err != nil {
		t.Fatalf("load saved chunk: %v", err)
	}
	entities, err := saved.Entities()
	if err != nil {
		t.Fatalf("read saved entities: %v", err)
	}
	itemDrops := 0
	for _, entity := range entities {
		drop, isItem, err := parseItemDropEntity(entity, 0)
		if err != nil {
			t.Fatalf("parse saved item drop: %v", err)
		}
		if isItem {
			itemDrops++
			if drop.Count != 50 {
				t.Errorf("saved merged item count = %d, want 50", drop.Count)
			}
		}
	}
	if itemDrops != 1 {
		t.Fatalf("saved item entity count = %d, want exactly one", itemDrops)
	}
}
