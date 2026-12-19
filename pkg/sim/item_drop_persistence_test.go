package sim

import (
	"math"
	"testing"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestItemDropsPersistAcrossSaveUnloadAndReload(t *testing.T) {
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
	chunk := world.NewChunk(world.ChunkPos{X: -1, Z: 2})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	nestedComponents := nbt.NewCompound()
	customData := nbt.NewCompound()
	customData.Put("origin", &nbt.StringTag{Value: "bundle-round-trip"})
	nestedComponents.Put("minecraft:custom_data", customData)
	stack := inventory.ItemStack{
		ItemID: inventory.ItemBundle, Count: 1, Damage: 4, BundleContentCount: 2,
		BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
			{ItemID: inventory.ItemDiamond, Count: 2},
			{ItemID: inventory.ItemStone, Count: 1, Damage: 42, Components: nestedComponents},
		},
	}
	drop := engine.SpawnItemDropStack(stack, Vec3{X: -1.5, Y: 65.25, Z: 32.5}, Vec3{X: .1, Y: .2}, .75)
	if drop == nil {
		t.Fatal("failed to spawn bundle item drop")
	}
	engine.mu.Lock()
	drop.Age = 7.25
	engine.mu.Unlock()
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save item drop: %v", err)
	}
	engine.StartTickLoop()
	defer engine.Stop()
	time.Sleep(120 * time.Millisecond)
	if err := engine.UnloadChunk(chunk.Pos); err != nil {
		t.Fatalf("unload item drop chunk: %v", err)
	}
	engine.Stop()
	if drops := engine.GetItemDrops(); len(drops) != 0 {
		t.Fatalf("unloaded chunk kept active drops: %+v", drops)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, chunk.Pos); err != nil {
		t.Fatalf("reload item drop chunk: %v", err)
	}
	drops := engine.GetItemDrops()
	if len(drops) != 1 {
		t.Fatalf("reloaded item drops = %+v, want one", drops)
	}
	got := drops[0]
	if got.ID != drop.ID || got.Dimension != 0 || got.ItemID != stack.ItemID || got.Count != 1 || got.Damage != 4 ||
		got.BundleContentCount != 2 || got.BundleContents[0].ItemID != inventory.ItemDiamond || got.BundleContents[0].Count != 2 ||
		got.BundleContents[1].ItemID != inventory.ItemStone || got.BundleContents[1].Damage != 42 || got.BundleContents[1].Components == nil ||
		got.BundleContents[1].Components.Get("minecraft:custom_data").(*nbt.CompoundTag).GetString("origin") != "bundle-round-trip" ||
		math.Abs(got.Age-drop.Age) > .026 || math.Abs(got.PickupDelay-drop.PickupDelay) > .026 ||
		got.Position != drop.Position || got.Velocity != drop.Velocity {
		t.Fatalf("restored drop = %+v, want %+v", got, *drop)
	}
}

func TestPickedUpItemDropIsRemovedFromSavedChunkEntities(t *testing.T) {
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
	chunk.SetBlock(0, 64, 0, inventory.ItemStone)
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("drop-pickup-persist", [16]byte{}, Vec3{X: .5, Y: 65, Z: .5})
	drop := engine.SpawnItemDrop(inventory.ItemDiamond, 3, Vec3{X: .5, Y: 65, Z: .5}, Vec3{})
	if drop == nil {
		t.Fatal("failed to spawn pickup test drop")
	}
	drop.PickupDelay = 0
	engine.Tick()
	if len(engine.GetItemDrops()) != 0 {
		t.Fatal("nearby player did not pick up the item drop")
	}
	if player.Inventory.Slots[0].ItemID != inventory.ItemDiamond || player.Inventory.Slots[0].Count != 3 {
		t.Fatalf("picked-up inventory stack = %+v", player.Inventory.Slots[0])
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save chunk after pickup: %v", err)
	}
	saved, err := storage.LoadChunk(chunk.Pos)
	if err != nil {
		t.Fatalf("load saved chunk: %v", err)
	}
	entities, err := saved.Entities()
	if err != nil {
		t.Fatalf("read saved entities: %v", err)
	}
	for _, entity := range entities {
		if entity.GetString("id") == "minecraft:item" {
			t.Fatalf("picked-up item remained in saved chunk: %#v", entity)
		}
	}
}

func TestMalformedItemEntityDoesNotPartiallyRestoreChunkDrops(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()

	position := world.ChunkPos{X: 1, Z: -1}
	chunk := world.NewChunk(position)
	valid, err := itemDropEntityNBT(&ItemDrop{
		ID: 77, Dimension: 0, ItemID: inventory.ItemDiamond, Count: 1,
		Position: Vec3{X: 16.5, Y: 65, Z: -0.5}, Velocity: Vec3{},
	})
	if err != nil {
		t.Fatalf("encode valid item entity: %v", err)
	}
	malformed := nbt.NewCompound()
	malformed.Put("id", &nbt.StringTag{Value: "minecraft:item"})
	malformed.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
		&nbt.DoubleTag{Value: 16.5}, &nbt.DoubleTag{Value: 65}, &nbt.DoubleTag{Value: -0.5},
	}})
	if err := chunk.SetEntities([]*nbt.CompoundTag{valid, malformed}); err != nil {
		t.Fatalf("set malformed test entities: %v", err)
	}
	if err := storage.SaveChunk(chunk); err != nil {
		t.Fatalf("save malformed test chunk: %v", err)
	}
	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	if loaded, err := engine.GetChunkInDimensionWithError(0, position); err == nil || loaded != nil {
		t.Fatalf("loaded chunk with malformed item entity: chunk=%v err=%v", loaded, err)
	}
	if len(engine.ItemDrops) != 0 {
		t.Fatalf("partially restored drops from rejected chunk: %+v", engine.ItemDrops)
	}
}

func TestEntitiesOutsideBuildHeightRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name  string
		y     float64
		dirty bool
	}{
		{"above clean chunk", float64(world.MaxWorldY) + 1.5, false},
		{"above dirty chunk", float64(world.MaxWorldY) + 1.5, true},
		{"below dirty chunk", float64(world.MinWorldY) - 0.25, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storage, err := world.NewSaveManager(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			engine := NewEngine()
			defer engine.CloseStorage()
			if err := engine.SetStorage(storage); err != nil {
				t.Fatal(err)
			}
			cp := world.ChunkPos{X: -1, Z: 1}
			chunk := world.NewChunk(cp)
			engine.LoadGeneratedChunk(cp, chunk)
			chunk.IsDirty = tc.dirty
			pos := Vec3{X: -0.25, Y: tc.y, Z: 17.5}
			if engine.SpawnItemDrop(inventory.ItemDiamond, 2, pos, Vec3{}) == nil {
				t.Fatal("spawn failed")
			}
			if !chunk.IsDirty {
				t.Fatal("drop did not mark chunk dirty")
			}
			if engine.SpawnMob(MobBee, pos) == nil {
				t.Fatal("bee spawn failed")
			}
			if err := engine.SaveAll(); err != nil {
				t.Fatal(err)
			}
			if err := engine.UnloadChunk(cp); err != nil {
				t.Fatal(err)
			}
			if _, err := engine.GetChunkInDimensionWithError(0, cp); err != nil {
				t.Fatal(err)
			}
			drops := engine.GetItemDrops()
			if len(drops) != 1 || drops[0].Position != pos || drops[0].Count != 2 || drops[0].ItemID != inventory.ItemDiamond {
				t.Fatal("drop did not round-trip")
			}
			mobs := engine.GetMobs()
			if len(mobs) != 1 || mobs[0].Position != pos || mobs[0].Type != MobBee {
				t.Fatal("bee did not round-trip")
			}
		})
	}
}

func TestChunkEntityHeightLimits(t *testing.T) {
	chunk := world.NewChunk(world.ChunkPos{})
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:item"})
	for _, y := range []float64{world.MinEntityY, world.MaxEntityY, world.MinEntityY - 0.25, world.MaxEntityY + 0.25} {
		entity.Put("Pos", floatList(1, y, 1))
		err := chunk.SetEntities([]*nbt.CompoundTag{entity})
		if (err == nil) != (y >= world.MinEntityY && y <= world.MaxEntityY) {
			t.Fatalf("height %v: %v", y, err)
		}
	}
}
