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
	if drops[0].Age > 2.1 || drops[0].PickupDelay > 0.2 {
		t.Fatalf("merge did not preserve the earlier age and pickup eligibility: %+v", drops[0])
	}
}

func TestTickMergesOnlyUpToItemStackLimit(t *testing.T) {
	engine := NewEngine()
	engine.SpawnItemDrop(inventory.ItemDiamond, 60, Vec3{X: 4, Y: 80, Z: 4}, Vec3{})
	engine.SpawnItemDrop(inventory.ItemDiamond, 10, Vec3{X: 4.1, Y: 80, Z: 4}, Vec3{})

	engine.Tick()

	drops := engine.GetItemDrops()
	if len(drops) != 2 {
		t.Fatalf("stack-limited drops = %+v, want a full stack and remainder", drops)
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
	if counts[0] != 6 || counts[1] != 64 {
		t.Fatalf("stack-limited counts = %v, want [6 64]", counts)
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
