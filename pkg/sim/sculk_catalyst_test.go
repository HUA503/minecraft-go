package sim

import (
	"math"
	"sort"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestMobKilledNearSculkCatalystUsesExactEightBlockRadius(t *testing.T) {
	engine := NewEngine()
	if engine.MobKilledNearSculkCatalyst(Vec3{X: 0.5, Y: 64.5, Z: 0.5}) {
		t.Fatal("reported catalyst proximity when the world contains none")
	}
	engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
	if !engine.MobKilledNearSculkCatalyst(Vec3{X: 0.5, Y: 64.5, Z: 0.5}) {
		t.Fatal("mob death at catalyst was not near it")
	}
	if !engine.MobKilledNearSculkCatalyst(Vec3{X: 8.5, Y: 64.5, Z: 0.5}) {
		t.Fatal("mob death exactly eight blocks away was not near catalyst")
	}
	if engine.MobKilledNearSculkCatalyst(Vec3{X: 8.501, Y: 64.5, Z: 0.5}) {
		t.Fatal("mob death outside eight-block radius was near catalyst")
	}
	if engine.MobKilledNearSculkCatalyst(Vec3{X: math.NaN(), Y: 64.5, Z: 0.5}) {
		t.Fatal("invalid mob position was treated as near catalyst")
	}
}

func TestSculkCatalystBloomsOnNearbyMobDeath(t *testing.T) {
	engine := NewEngine()
	engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
	engine.SetBlock(3, 63, 0, inventory.ItemStone)
	mob := engine.SpawnMob(MobZombie, Vec3{X: 3.5, Y: 64, Z: 0.5})
	if mob == nil {
		t.Fatal("failed to spawn test zombie")
	}
	if _, killed := engine.DamageMob(mob.ID, 100); !killed {
		t.Fatal("lethal damage did not kill zombie")
	}
	if got := engine.GetBlock(3, 63, 0); got != inventory.ItemSculk {
		t.Fatalf("supported block under nearby death became %d, want sculk", got)
	}
}

func TestSculkCatalystCanBeAboveDeathPosition(t *testing.T) {
	engine := NewEngine()
	engine.SetBlock(0, 70, 0, inventory.ItemSculkCatalyst)
	engine.SetBlock(3, 63, 0, inventory.ItemStone)
	mob := engine.SpawnMob(MobZombie, Vec3{X: 3.5, Y: 64, Z: 0.5})
	if mob == nil {
		t.Fatal("failed to spawn test zombie")
	}
	if _, killed := engine.DamageMob(mob.ID, 100); !killed {
		t.Fatal("lethal damage did not kill zombie")
	}
	if got := engine.GetBlock(3, 63, 0); got != inventory.ItemSculk {
		t.Fatalf("supported block under death above catalyst became %d, want sculk", got)
	}
}

func TestDaylightBurningMobDeathTriggersSculkCatalyst(t *testing.T) {
	engine := NewEngine()
	engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
	engine.SetBlock(3, 63, 0, inventory.ItemStone)
	mob := engine.SpawnMob(MobZombie, Vec3{X: 3.5, Y: 64, Z: 0.5})
	if mob == nil {
		t.Fatal("failed to spawn test zombie")
	}
	mob.Health = 1
	engine.WorldTime = 1000
	engine.TickCount = 20
	mob.TickMob(engine)
	if mob.IsAlive {
		t.Fatal("daylight burning did not kill low-health zombie")
	}
	if got := engine.GetBlock(3, 63, 0); got != inventory.ItemSculk {
		t.Fatalf("daylight death left support block %d, want sculk", got)
	}
}

func TestTridentKillTriggersSculkCatalyst(t *testing.T) {
	engine := NewEngine()
	engine.SetWorldTime(18000)
	engine.SetBlock(0, 64, 3, inventory.ItemSculkCatalyst)
	engine.SetBlock(0, 63, 3, inventory.ItemStone)
	mob := engine.SpawnMob(MobZombie, Vec3{Y: 64, Z: 3})
	if mob == nil {
		t.Fatal("failed to spawn test zombie")
	}
	mob.Health = 8
	engine.SpawnTridentProjectile(1, inventory.ItemStack{ItemID: inventory.ItemTrident, Count: 1}, Vec3{Y: 65}, Vec3{Z: 3}, false)
	engine.Tick()
	if mob.IsAlive {
		t.Fatal("trident did not kill low-health zombie")
	}
	if got := engine.GetBlock(0, 63, 3); got != inventory.ItemSculk {
		t.Fatalf("trident death left support block %d, want sculk", got)
	}
}

func TestSculkCatalystConvertsSurfaceBlocksUpToMobExperienceReward(t *testing.T) {
	engine := NewEngine()
	engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
	for x := int32(1); x <= 5; x++ {
		for z := int32(-2); z <= 2; z++ {
			engine.SetBlock(x, 63, z, inventory.ItemStone)
		}
	}
	mob := engine.SpawnMob(MobZombie, Vec3{X: 3.5, Y: 64, Z: 0.5})
	if mob == nil {
		t.Fatal("failed to spawn test zombie")
	}
	if _, killed := engine.DamageMob(mob.ID, 100); !killed {
		t.Fatal("lethal damage did not kill zombie")
	}
	converted := 0
	for x := int32(1); x <= 5; x++ {
		for z := int32(-2); z <= 2; z++ {
			if engine.GetBlock(x, 63, z) == inventory.ItemSculk {
				converted++
			}
		}
	}
	if converted != 5 {
		t.Fatalf("zombie death converted %d surface blocks, want 5 XP charges", converted)
	}
}

func TestSculkCatalystGrowthIsSavedToRegion(t *testing.T) {
	dir := t.TempDir()
	storage, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatalf("create save manager: %v", err)
	}
	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("configure engine storage: %v", err)
	}
	for _, block := range []struct {
		pos   world.BlockPos
		state int32
	}{{world.BlockPos{X: 0, Y: 64, Z: 0}, inventory.ItemSculkCatalyst}, {world.BlockPos{X: 3, Y: 63, Z: 0}, inventory.ItemStone}} {
		if !engine.SetBlockChecked(block.pos.X, block.pos.Y, block.pos.Z, block.state) {
			t.Fatalf("set block %d at %v", block.state, block.pos)
		}
	}
	mob := engine.SpawnMob(MobZombie, Vec3{X: 3.5, Y: 64, Z: 0.5})
	if mob == nil {
		t.Fatal("failed to spawn test zombie")
	}
	if _, killed := engine.DamageMob(mob.ID, 100); !killed {
		t.Fatal("lethal damage did not kill zombie")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save grown chunk: %v", err)
	}
	if err := engine.CloseStorage(); err != nil {
		t.Fatalf("close storage: %v", err)
	}

	reopened, err := world.NewSaveManager(dir)
	if err != nil {
		t.Fatalf("reopen save manager: %v", err)
	}
	defer reopened.Close()
	chunk, err := reopened.LoadChunk(world.ChunkPos{})
	if err != nil {
		t.Fatalf("load grown chunk: %v", err)
	}
	if got := chunk.GetBlock(3, 63, 0); got != inventory.ItemSculk {
		t.Fatalf("saved catalyst growth block = %d, want sculk", got)
	}
}

func TestSculkCatalystDoesNotGrowForOutOfRangeOrZeroExperienceDeaths(t *testing.T) {
	t.Run("out of range", func(t *testing.T) {
		engine := NewEngine()
		engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
		engine.SetBlock(8, 63, 0, inventory.ItemStone)
		mob := engine.SpawnMob(MobZombie, Vec3{X: 8.75, Y: 64, Z: 0.5})
		if mob == nil {
			t.Fatal("failed to spawn test zombie")
		}
		if _, killed := engine.DamageMob(mob.ID, 100); !killed {
			t.Fatal("lethal damage did not kill zombie")
		}
		if got := engine.GetBlock(8, 63, 0); got != inventory.ItemStone {
			t.Fatalf("out-of-range death changed support block to %d", got)
		}
	})

	t.Run("zero experience", func(t *testing.T) {
		engine := NewEngine()
		engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
		engine.SetBlock(3, 63, 0, inventory.ItemStone)
		mob := engine.SpawnMob(MobBat, Vec3{X: 3.5, Y: 64, Z: 0.5})
		if mob == nil {
			t.Fatal("failed to spawn test bat")
		}
		if _, killed := engine.DamageMob(mob.ID, 100); !killed {
			t.Fatal("lethal damage did not kill bat")
		}
		if got := engine.GetBlock(3, 63, 0); got != inventory.ItemStone {
			t.Fatalf("zero-XP death changed support block to %d", got)
		}
	})
}

func TestSculkCatalystRequiresSupportedSculkReplaceableGround(t *testing.T) {
	engine := NewEngine()
	engine.SetBlock(0, 64, 0, inventory.ItemSculkCatalyst)
	const bedrockID int32 = 7
	engine.SetBlock(3, 63, 0, bedrockID)
	mob := engine.SpawnMob(MobZombie, Vec3{X: 3.5, Y: 64, Z: 0.5})
	if mob == nil {
		t.Fatal("failed to spawn test zombie")
	}
	if _, killed := engine.DamageMob(mob.ID, 100); !killed {
		t.Fatal("lethal damage did not kill zombie")
	}
	if got := engine.GetBlock(3, 63, 0); got != bedrockID {
		t.Fatalf("non-replaceable ground changed to %d", got)
	}
}

func TestSculkCatalystUsesVanillaReplaceableTerrainFamilies(t *testing.T) {
	var unmapped []string
	for name := range sculkReplaceableRegistryNames {
		id, ok := inventory.ItemIDByRegistryName(name)
		if !ok {
			unmapped = append(unmapped, name)
		} else if !sculkReplaceableBlock(id) {
			t.Errorf("tag member %s (runtime ID %d) is not accepted by sculkReplaceableBlock", name, id)
		}
	}
	sort.Strings(unmapped)
	if len(unmapped) > 0 {
		t.Fatalf("Java sculk_replaceable entries missing from the local block registry: %v", unmapped)
	}
	for _, name := range []string{
		"minecraft:stone", "minecraft:granite", "minecraft:deepslate",
		"minecraft:coarse_dirt", "minecraft:mud", "minecraft:pale_moss_block",
		"minecraft:blue_terracotta", "minecraft:warped_nylium", "minecraft:blackstone",
		"minecraft:red_sand", "minecraft:soul_soil", "minecraft:calcite",
		"minecraft:dripstone_block", "minecraft:cinnabar",
	} {
		id, ok := inventory.ItemIDByRegistryName(name)
		if !ok {
			t.Fatalf("tagged sculk substrate %s has no local block registry entry", name)
		}
		if !sculkReplaceableBlock(id) {
			t.Errorf("tagged sculk substrate %s (runtime ID %d) is rejected", name, id)
		}
	}
	for _, name := range []string{"minecraft:gold_block", "minecraft:bedrock", "minecraft:obsidian"} {
		id, ok := inventory.ItemIDByRegistryName(name)
		if !ok {
			t.Fatalf("control block %s has no local block registry entry", name)
		}
		if sculkReplaceableBlock(id) {
			t.Errorf("non-tagged control block %s (runtime ID %d) is accepted", name, id)
		}
	}
}

func TestSculkConstructionConsumesTenChargesAndGeneratesNonSummoningShrieker(t *testing.T) {
	engine := NewEngine()
	origin := world.BlockPos{X: 0, Y: 64, Z: 0}
	position := world.BlockPos{X: 3, Y: 64, Z: 3}
	engine.SetBlock(position.X, position.Y, position.Z, inventory.ItemSculk)
	engine.mu.Lock()
	engine.randomTickState = sculkRandomSeedForRolls(0, 0)
	spent := engine.tryGrowSculkDeviceLocked(position, origin, origin, 10)
	engine.mu.Unlock()
	if spent != 10 {
		t.Fatalf("construction spent %d charges, want 10", spent)
	}
	state := engine.GetBlock(position.X, position.Y+1, position.Z)
	if state != inventory.ItemSculkShrieker {
		t.Fatalf("generated shrieker state=%d, want non-summoning default %d", state, inventory.ItemSculkShrieker)
	}
	if inventory.BlockItemForState(state) != inventory.ItemSculkShrieker {
		t.Fatal("generated shrieker state lost its item identity")
	}
}

func TestSculkConstructionCanGenerateSensor(t *testing.T) {
	engine := NewEngine()
	origin := world.BlockPos{X: 0, Y: 64, Z: 0}
	position := world.BlockPos{X: 3, Y: 64, Z: 3}
	engine.SetBlock(position.X, position.Y, position.Z, inventory.ItemSculk)
	engine.mu.Lock()
	engine.randomTickState = sculkRandomSeedForRolls(0, 1)
	spent := engine.tryGrowSculkDeviceLocked(position, origin, origin, 10)
	engine.mu.Unlock()
	if spent != 10 || engine.GetBlock(position.X, position.Y+1, position.Z) != inventory.ItemSculkSensor {
		t.Fatalf("sensor construction spent=%d, block above=%d", spent, engine.GetBlock(position.X, position.Y+1, position.Z))
	}
}

func TestSculkConstructionHonorsDistanceAirAndDensityLimit(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*Engine, world.BlockPos, world.BlockPos)
	}{
		{name: "within four blocks", setup: func(engine *Engine, _, _ world.BlockPos) {}},
		{name: "blocked above", setup: func(engine *Engine, position, _ world.BlockPos) {
			engine.SetBlock(position.X, position.Y+1, position.Z, inventory.ItemStone)
		}},
		{name: "density limit", setup: func(engine *Engine, _, origin world.BlockPos) {
			engine.SetBlock(origin.X+1, origin.Y, origin.Z, inventory.ItemSculkSensor)
			engine.SetBlock(origin.X+2, origin.Y, origin.Z, inventory.ItemSculkShrieker)
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			origin := world.BlockPos{X: 0, Y: 64, Z: 0}
			position := world.BlockPos{X: 3, Y: 64, Z: 3}
			if test.name == "within four blocks" {
				position = world.BlockPos{X: 2, Y: 64, Z: 2}
			}
			engine.SetBlock(position.X, position.Y, position.Z, inventory.ItemSculk)
			test.setup(engine, position, origin)
			engine.mu.Lock()
			engine.randomTickState = sculkRandomSeedForRolls(0, 0)
			spent := engine.tryGrowSculkDeviceLocked(position, origin, origin, 10)
			engine.mu.Unlock()
			if spent != 0 {
				t.Fatalf("ineligible construction spent %d charges", spent)
			}
			if test.name == "within four blocks" && engine.GetBlock(position.X, position.Y+1, position.Z) != 0 {
				t.Fatalf("ineligible construction placed block above sculk")
			}
			if test.name == "blocked above" && engine.GetBlock(position.X, position.Y+1, position.Z) != inventory.ItemStone {
				t.Fatal("ineligible construction replaced the blocking block")
			}
		})
	}
}

func sculkRandomSeedForRolls(first, second uint64) uint64 {
	step := func(state uint64) uint64 {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		return state
	}
	for seed := uint64(1); ; seed++ {
		one := step(seed)
		two := step(one)
		if one%10 == first && two%10 == second {
			return seed
		}
	}
}
