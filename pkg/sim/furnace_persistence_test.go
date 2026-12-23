package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSavedFurnacesRoundTripAndRemainDimensionScoped(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 4, Y: 64, Z: -8}
	engine.UpdateFurnace(pos, func(overworld inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		overworld.InputSlot = inventory.ItemStack{ItemID: 15, Count: 2}
		overworld.FuelSlot = inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1}
		overworld.BurnTimeRemaining = 600
		overworld.MaxBurnTime = 1600
		overworld.CookTimeProgress = 75
		return overworld
	})

	engine.SwitchDimension(1)
	engine.UpdateFurnace(pos, func(nether inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		nether.Kind = inventory.FurnaceSmoker
		nether.CookTimeTotal = 100
		nether.OutputSlot = inventory.ItemStack{ItemID: inventory.ItemGoldIngot, Count: 3}
		return nether
	})

	saved := engine.SavedFurnaces()
	if len(saved) != 2 || saved[0].Dimension != 0 || saved[1].Dimension != 1 {
		t.Fatalf("dimensioned furnace snapshot = %+v", saved)
	}
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create world storage: %v", err)
	}
	defer storage.Close()
	if err := storage.SaveLevel(&world.LevelData{Seed: 1, LevelName: "furnace round trip", Furnaces: saved}); err != nil {
		t.Fatalf("save furnace data: %v", err)
	}
	level, err := storage.LoadLevel()
	if err != nil {
		t.Fatalf("load furnace data: %v", err)
	}

	restored := NewEngine()
	if err := restored.RestoreFurnaces(level.Furnaces); err != nil {
		t.Fatalf("restore furnaces: %v", err)
	}
	if got := restored.FurnaceSnapshot(pos); got.InputSlot.ItemID != 15 || got.InputSlot.Count != 2 || !got.OutputSlot.IsEmpty() {
		t.Fatalf("restored Overworld furnace = %+v", got)
	}
	restored.SwitchDimension(1)
	if got := restored.FurnaceSnapshot(pos); got.OutputSlot.ItemID != inventory.ItemGoldIngot || got.OutputSlot.Count != 3 || got.InputSlot.ItemID != 0 {
		t.Fatalf("restored Nether furnace = %+v", got)
	}
	if got := restored.FurnaceSnapshot(pos); got.Kind != inventory.FurnaceSmoker || got.CookTimeTotal != 100 {
		t.Fatalf("restored Nether furnace kind/timing = %+v", got)
	}
	restored.SwitchDimension(0)
	if got := restored.FurnaceSnapshot(pos); got.InputSlot.ItemID != 15 || got.InputSlot.Count != 2 || got.BurnTimeRemaining != 600 || got.CookTimeProgress != 75 {
		t.Fatalf("restored Overworld furnace after dimension switch = %+v", got)
	}
}

func TestSavedBrewingStandsRoundTripAndRemainDimensionScoped(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: -12, Y: 71, Z: 9}
	engine.UpdateBrewingStand(pos, func(stand inventory.BrewingStandBlockEntity) inventory.BrewingStandBlockEntity {
		stand.BottleSlots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:water")
		stand.BottleSlots[2] = inventory.PotionStack(inventory.ItemSplashPotion, "minecraft:awkward")
		stand.Ingredient = inventory.ItemStack{ItemID: inventory.ItemNetherWart, Count: 3}
		stand.Fuel = 12
		stand.BrewTime = 173
		return stand
	})
	engine.SwitchDimension(1)
	engine.UpdateBrewingStand(pos, func(stand inventory.BrewingStandBlockEntity) inventory.BrewingStandBlockEntity {
		stand.Ingredient = inventory.ItemStack{ItemID: inventory.ItemSugar, Count: 1}
		stand.Fuel = 4
		return stand
	})

	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create world storage: %v", err)
	}
	defer storage.Close()
	if err := storage.SaveLevel(&world.LevelData{Seed: 1, LevelName: "brewing stand round trip", BrewingStands: engine.SavedBrewingStands()}); err != nil {
		t.Fatalf("save brewing stand data: %v", err)
	}
	level, err := storage.LoadLevel()
	if err != nil {
		t.Fatalf("load brewing stand data: %v", err)
	}
	if len(level.BrewingStands) != 2 || level.BrewingStands[0].Dimension != 0 || level.BrewingStands[1].Dimension != 1 {
		t.Fatalf("dimensioned brewing stand snapshot = %+v", level.BrewingStands)
	}
	restored := NewEngine()
	if err := restored.RestoreBrewingStands(level.BrewingStands); err != nil {
		t.Fatalf("restore brewing stands: %v", err)
	}
	got := restored.BrewingStandSnapshot(pos)
	if got.BottleSlots[0].ItemID != inventory.ItemWaterPotion || inventory.PotionType(got.BottleSlots[0]) != "minecraft:water" ||
		got.BottleSlots[2].ItemID != inventory.ItemSplashPotion || inventory.PotionType(got.BottleSlots[2]) != "minecraft:awkward" ||
		got.Ingredient.ItemID != inventory.ItemNetherWart || got.Ingredient.Count != 3 || got.Fuel != 12 || got.BrewTime != 173 {
		t.Fatalf("restored Overworld brewing stand = %+v", got)
	}
	restored.SwitchDimension(1)
	got = restored.BrewingStandSnapshot(pos)
	if got.Ingredient.ItemID != inventory.ItemSugar || got.Fuel != 4 || !got.BottleSlots[0].IsEmpty() {
		t.Fatalf("restored Nether brewing stand = %+v", got)
	}
}

func TestFurnaceSnapshotIsDetachedFromEngineState(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 2, Y: 70, Z: 3}
	engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		furnace.InputSlot = inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1}
		return furnace
	})

	snapshot := engine.FurnaceSnapshot(pos)
	snapshot.InputSlot.Count = 64
	if got := engine.FurnaceSnapshot(pos).InputSlot.Count; got != 1 {
		t.Fatalf("mutating detached snapshot changed engine state: got count %d, want 1", got)
	}

	engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		furnace.InputSlot.Count++
		return furnace
	})
	if got := engine.FurnaceSnapshot(pos).InputSlot.Count; got != 2 {
		t.Fatalf("locked update did not persist: got count %d, want 2", got)
	}
}

func TestSaveAllPersistsFurnaceInChunkBlockEntities(t *testing.T) {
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
	pos := world.BlockPos{X: -17, Y: 65, Z: 49}
	cp := pos.ToChunkPos()
	chunk := world.NewChunk(cp)
	chest := nbt.NewCompound()
	chest.Put("id", &nbt.StringTag{Value: "minecraft:chest"})
	chest.Put("x", &nbt.IntTag{Value: -18})
	chest.Put("y", &nbt.IntTag{Value: 65})
	chest.Put("z", &nbt.IntTag{Value: 49})
	chest.Put("CustomName", &nbt.StringTag{Value: "keep this unknown block entity"})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{chest}); err != nil {
		t.Fatalf("seed unrelated block entity: %v", err)
	}
	engine.LoadGeneratedChunk(cp, chunk)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemFurnace) {
		t.Fatal("place furnace block")
	}
	engine.UpdateFurnace(pos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
		furnace.InputSlot = inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 2}
		furnace.FuelSlot = inventory.ItemStack{ItemID: inventory.ItemStick, Count: 3}
		furnace.BurnTimeRemaining = 55
		furnace.MaxBurnTime = 100
		furnace.CookTimeProgress = 17
		return furnace
	})
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save chunks: %v", err)
	}

	savedChunk, err := storage.LoadChunk(cp)
	if err != nil {
		t.Fatalf("load saved chunk: %v", err)
	}
	entities, err := savedChunk.BlockEntities()
	if err != nil || len(entities) != 2 {
		t.Fatalf("saved chunk block_entities = %#v, err=%v", entities, err)
	}
	var savedFurnace, savedChest *nbt.CompoundTag
	for _, entity := range entities {
		switch entity.GetString("id") {
		case "minecraft:furnace":
			savedFurnace = entity
		case "minecraft:chest":
			savedChest = entity
		}
	}
	if savedFurnace == nil || savedChest == nil || savedChest.GetString("CustomName") != "keep this unknown block entity" {
		t.Fatalf("save lost or changed block entities: %#v", entities)
	}
	items, ok := savedFurnace.Get("Items").(*nbt.ListTag)
	if !ok || len(items.Elements) != 2 {
		t.Fatalf("saved furnace Items = %#v", savedFurnace.Get("Items"))
	}

	restored := NewEngine()
	defer restored.CloseStorage()
	if err := restored.SetStorage(storage); err != nil {
		t.Fatalf("set restored storage: %v", err)
	}
	if _, err := restored.GetChunkInDimensionWithError(0, cp); err != nil {
		t.Fatalf("load furnace chunk into engine: %v", err)
	}
	furnace := restored.FurnaceSnapshot(pos)
	if furnace.InputSlot.ItemID != inventory.ItemCoal || furnace.InputSlot.Count != 2 ||
		furnace.FuelSlot.ItemID != inventory.ItemStick || furnace.FuelSlot.Count != 3 ||
		furnace.BurnTimeRemaining != 55 || furnace.MaxBurnTime != 100 || furnace.CookTimeProgress != 17 {
		t.Fatalf("restored furnace state = %+v", furnace)
	}
}

func TestEngineLoadsVanillaNamedFurnaceBlockEntity(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()

	pos := world.BlockPos{X: 3, Y: 70, Z: 5}
	chunk := world.NewChunk(pos.ToChunkPos())
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemFurnace)
	item := nbt.NewCompound()
	item.Put("Slot", &nbt.ByteTag{Value: 0})
	item.Put("id", &nbt.StringTag{Value: "minecraft:iron_ore"})
	item.Put("count", &nbt.IntTag{Value: 2})
	items := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{item}}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:furnace"})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	entity.Put("Items", items)
	entity.Put("BurnTime", &nbt.ShortTag{Value: 10})
	entity.Put("CookTime", &nbt.ShortTag{Value: 5})
	entity.Put("CookTimeTotal", &nbt.ShortTag{Value: 200})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatalf("set vanilla-style block entity: %v", err)
	}
	if err := storage.SaveChunk(chunk); err != nil {
		t.Fatalf("save vanilla-style chunk: %v", err)
	}

	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set engine storage: %v", err)
	}
	defer engine.CloseStorage()
	if _, err := engine.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatalf("load chunk: %v", err)
	}
	wantID, ok := inventory.ItemIDByRegistryName("minecraft:iron_ore")
	if !ok {
		t.Fatal("iron ore registry ID is not mapped")
	}
	furnace := engine.FurnaceSnapshot(pos)
	if furnace.InputSlot.ItemID != wantID || furnace.InputSlot.Count != 2 || furnace.BurnTimeRemaining != 10 ||
		furnace.MaxBurnTime != 10 || furnace.CookTimeProgress != 5 || furnace.CookTimeTotal != 200 {
		t.Fatalf("loaded vanilla-style furnace = %+v", furnace)
	}
}

func TestSmokerAndBlastFurnaceBlockEntityPersistence(t *testing.T) {
	for _, tc := range []struct {
		name     string
		blockID  int32
		entityID string
		kind     inventory.FurnaceKind
	}{
		{"smoker", inventory.ItemSmoker, "minecraft:smoker", inventory.FurnaceSmoker},
		{"blast_furnace", inventory.ItemBlastFurnace, "minecraft:blast_furnace", inventory.FurnaceBlast},
	} {
		t.Run(tc.name, func(t *testing.T) {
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
			pos := world.BlockPos{X: 4, Y: 70, Z: 6}
			chunk := world.NewChunk(pos.ToChunkPos())
			engine.LoadGeneratedChunk(pos.ToChunkPos(), chunk)
			if !engine.PlaceBlock(1, pos, tc.blockID) {
				t.Fatal("place furnace variant")
			}
			if got := engine.FurnaceSnapshot(pos); got.Kind != tc.kind || got.CookTimeTotal != 100 {
				t.Fatalf("placed furnace = %+v, want kind %d with 100 tick cook time", got, tc.kind)
			}
			if err := engine.SaveAll(); err != nil {
				t.Fatalf("save variant: %v", err)
			}
			savedChunk, err := storage.LoadChunk(pos.ToChunkPos())
			if err != nil {
				t.Fatalf("load saved chunk: %v", err)
			}
			entities, err := savedChunk.BlockEntities()
			if err != nil || len(entities) != 1 || entities[0].GetString("id") != tc.entityID {
				t.Fatalf("saved block entity = %#v, err=%v; want %s", entities, err, tc.entityID)
			}
			restored := NewEngine()
			defer restored.CloseStorage()
			if err := restored.SetStorage(storage); err != nil {
				t.Fatalf("set restored storage: %v", err)
			}
			defer restored.CloseStorage()
			if _, err := restored.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
				t.Fatalf("load variant chunk: %v", err)
			}
			if got := restored.FurnaceSnapshot(pos); got.Kind != tc.kind || got.CookTimeTotal != 100 {
				t.Fatalf("restored furnace = %+v, want kind %d and 100 tick cook time", got, tc.kind)
			}
		})
	}
}
