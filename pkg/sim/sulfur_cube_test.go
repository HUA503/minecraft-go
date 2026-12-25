package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSulfurCubeMobAndSizePersistAcrossChunkReload(t *testing.T) {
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
	mob := engine.SpawnMob(MobSulfurCube, Vec3{X: 4.5, Y: 65, Z: 6.5})
	if mob == nil || mob.SulfurCubeSize != 2 {
		t.Fatalf("default sulfur cube = %+v", mob)
	}
	mob.SulfurCubeSize = 1
	mob.MaxHealth = 4
	mob.Health = 3
	mob.Velocity = Vec3{X: .04, Y: .1, Z: -.03}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save sulfur cube: %v", err)
	}
	if err := engine.UnloadChunk(chunk.Pos); err != nil {
		t.Fatalf("unload sulfur cube chunk: %v", err)
	}
	if len(engine.GetMobs()) != 0 {
		t.Fatalf("unloaded chunk kept sulfur cube: %+v", engine.GetMobs())
	}
	if _, err := engine.GetChunkInDimensionWithError(0, chunk.Pos); err != nil {
		t.Fatalf("reload sulfur cube chunk: %v", err)
	}
	mobs := engine.GetMobs()
	if len(mobs) != 1 {
		t.Fatalf("reloaded mobs=%+v, want one sulfur cube", mobs)
	}
	got := mobs[0]
	if got.Type != MobSulfurCube || got.SulfurCubeSize != 1 || got.Health != 3 || got.MaxHealth != 4 || got.Velocity != mob.Velocity {
		t.Fatalf("restored sulfur cube=%+v, want size, health and motion from %+v", got, *mob)
	}
}

func TestSulfurCubeBucketCaptureAndReleaseInSurvivalAndCreative(t *testing.T) {
	for _, creative := range []bool{false, true} {
		name := "survival"
		if creative {
			name = "creative"
		}
		t.Run(name, func(t *testing.T) {
			engine := NewEngine()
			defer engine.CloseStorage()
			engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
			player := engine.AddPlayer("sulfur bucket "+name, [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
			if creative {
				player.GameMode = 1
			}
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 2}
			mob := engine.SpawnMob(MobSulfurCube, Vec3{X: .5, Y: 65, Z: 3.5})
			if mob == nil {
				t.Fatal("spawn sulfur cube")
			}
			mob.SulfurCubeSize = 1
			mob.MaxHealth = 4
			mob.Health = 3
			mob.Velocity = Vec3{X: .03, Y: .12, Z: -.02}
			mob.AgeTicks = -41
			if targeted, captured := engine.CaptureSulfurCubeInFront(player.ID, Vec3{X: .5, Y: 65.25, Z: .5}, Vec3{Z: 1}, 5); !targeted || !captured {
				t.Fatalf("capture result targeted=%t captured=%t", targeted, captured)
			}
			mobs := engine.GetMobs()
			if len(mobs) != 0 {
				t.Fatalf("captured sulfur cube stayed alive: %+v", mobs)
			}
			if creative {
				if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemBucket || got.Count != 2 {
					t.Fatalf("creative empty bucket changed: %+v", got)
				}
			} else if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemBucket || got.Count != 1 {
				t.Fatalf("survival empty bucket stack=%+v, want one remaining", got)
			}
			filledSlot := -1
			for index, stack := range player.Inventory.Slots {
				if stack.ItemID == inventory.ItemSulfurCubeBucket && stack.Count == 1 {
					filledSlot = index
					break
				}
			}
			if filledSlot < 0 {
				t.Fatal("capture did not add a sulfur cube bucket")
			}
			player.Inventory.SelectedHotbar = filledSlot
			if !engine.ReleaseSulfurCubeFromBucket(player.ID, Vec3{X: 2.5, Y: 65, Z: 2.5}) {
				t.Fatal("release sulfur cube")
			}
			mobs = engine.GetMobs()
			if len(mobs) != 1 || mobs[0].Type != MobSulfurCube || mobs[0].SulfurCubeSize != 1 || mobs[0].Health != 3 || mobs[0].MaxHealth != 4 || mobs[0].Velocity != (Vec3{X: .03, Y: .12, Z: -.02}) || mobs[0].AgeTicks != -41 {
				t.Fatalf("released mobs=%+v, want captured cube state", mobs)
			}
			if creative {
				if got := player.Inventory.Slots[filledSlot]; got.ItemID != inventory.ItemSulfurCubeBucket || got.Count != 1 {
					t.Fatalf("creative filled bucket changed: %+v", got)
				}
			} else if got := player.Inventory.Slots[filledSlot]; got.ItemID != inventory.ItemBucket || got.Count != 1 {
				t.Fatalf("survival release result=%+v, want empty bucket", got)
			}
		})
	}
}

func TestSulfurCubeBucketRejectsMalformedDataWithoutConsumingBucket(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("invalid sulfur bucket", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	data := nbt.NewCompound()
	data.Put("id", &nbt.StringTag{Value: "minecraft:sulfur_cube"})
	data.Put("MinecraftGoSulfurCubeSize", &nbt.IntTag{Value: 9})
	components := nbt.NewCompound()
	components.Put(sulfurCubeBucketEntityData, data)
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemSulfurCubeBucket, Count: 1, Components: components}
	before := player.Inventory.Slots[0]
	if engine.ReleaseSulfurCubeFromBucket(player.ID, Vec3{X: 2.5, Y: 65, Z: 2.5}) {
		t.Fatal("malformed bucket data was accepted")
	}
	if player.Inventory.Slots[0] != before || len(engine.GetMobs()) != 0 {
		t.Fatal("malformed bucket changed inventory or spawned an entity")
	}
}

func TestLargeSulfurCubeSplitsIntoTwoSmallCubesOnDeath(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	mob := engine.SpawnMob(MobSulfurCube, Vec3{X: 4.5, Y: 65, Z: 4.5})
	if mob == nil {
		t.Fatal("spawn large sulfur cube")
	}
	if _, killed := engine.DamageMob(mob.ID, mob.Health); !killed {
		t.Fatal("large sulfur cube did not die")
	}
	mobs := engine.GetMobs()
	if len(mobs) != 2 {
		t.Fatalf("split sulfur cubes=%+v, want two", mobs)
	}
	for _, child := range mobs {
		if child.Type != MobSulfurCube || child.SulfurCubeSize != 1 || child.Health != 4 || child.MaxHealth != 4 {
			t.Errorf("split child=%+v, want a full-health small sulfur cube", child)
		}
	}
}

func TestSulfurCubeBucketEntityDataSurvivesPlayerSaveRoundTrip(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	mob := NewMobEntity(7, MobSulfurCube, Vec3{X: 1.5, Y: 64, Z: 1.5})
	mob.SulfurCubeSize = 1
	mob.MaxHealth = 4
	mob.Health = 2.5
	mob.Velocity = Vec3{X: .1, Y: -.04, Z: .02}
	mob.AgeTicks = -12
	stack := sulfurCubeBucketStack(mob)
	level := &world.LevelData{Player: &world.PlayerSaveData{
		Health: 20, Hunger: 20,
		Inventory: []world.SavedItemStack{{Slot: 0, ItemID: stack.ItemID, Count: stack.Count, Components: stack.Components}},
	}}
	if err := storage.SaveLevel(level); err != nil {
		t.Fatalf("save player bucket stack: %v", err)
	}
	reloaded, err := storage.LoadLevel()
	if err != nil {
		t.Fatalf("load player bucket stack: %v", err)
	}
	if reloaded.Player == nil || len(reloaded.Player.Inventory) != 1 {
		t.Fatalf("reloaded player inventory=%+v", reloaded.Player)
	}
	got, ok := sulfurCubeFromBucket(inventory.ItemStack{
		ItemID: reloaded.Player.Inventory[0].ItemID, Count: reloaded.Player.Inventory[0].Count,
		Components: reloaded.Player.Inventory[0].Components,
	}, Vec3{X: 3.5, Y: 64, Z: 3.5})
	if !ok || got.SulfurCubeSize != 1 || got.Health != 2.5 || got.MaxHealth != 4 || got.Velocity != mob.Velocity || got.AgeTicks != -12 {
		t.Fatalf("restored bucket entity=%+v, valid=%t", got, ok)
	}
}

func TestSulfurCubeBucketCaptureHonorsBlocksAndInventoryCapacity(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("sulfur bucket blocked test", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
	mob := engine.SpawnMob(MobSulfurCube, Vec3{X: .5, Y: 65, Z: 3.5})
	if mob == nil {
		t.Fatal("spawn sulfur cube")
	}
	engine.SetBlock(0, 65, 2, inventory.ItemStone)
	if targeted, captured := engine.CaptureSulfurCubeInFront(player.ID, Vec3{X: .5, Y: 65.25, Z: .5}, Vec3{Z: 1}, 5); !targeted || captured {
		t.Fatalf("blocked capture result targeted=%t captured=%t", targeted, captured)
	}
	if len(engine.GetMobs()) != 1 || player.Inventory.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatal("blocked capture changed mob or inventory")
	}

	engine.SetBlock(0, 65, 2, inventory.ItemAir)
	player.GameMode = 1
	for index := 0; index < len(player.Inventory.Slots); index++ {
		player.Inventory.Slots[index] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: inventory.GetMaxStackSize(inventory.ItemStone)}
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
	if targeted, captured := engine.CaptureSulfurCubeInFront(player.ID, Vec3{X: .5, Y: 65.25, Z: .5}, Vec3{Z: 1}, 5); !targeted || captured {
		t.Fatalf("full-inventory capture result targeted=%t captured=%t", targeted, captured)
	}
	if len(engine.GetMobs()) != 1 || player.Inventory.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatal("failed capture changed mob or inventory")
	}
}
