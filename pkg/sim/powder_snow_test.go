package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestPlayerUsesPowderSnowBucket(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("powder-snow-bucket", [16]byte{}, Vec3{X: 8.5, Y: 66, Z: 8.5})
	clicked := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(clicked.X, clicked.Y, clicked.Z, inventory.ItemStone) {
		t.Fatal("place support block")
	}
	slot := player.Inventory.SelectedHotbar
	player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}

	placed, used := engine.UsePowderSnowBucket(player.ID, clicked, world.BlockPos{Y: 1})
	if !used || placed != (world.BlockPos{X: 8, Y: 65, Z: 8}) || engine.GetBlock(placed.X, placed.Y, placed.Z) != inventory.ItemPowderSnow {
		t.Fatalf("powder snow placement=(%+v,%v), state=%d", placed, used, engine.GetBlock(placed.X, placed.Y, placed.Z))
	}
	if got := player.Inventory.Slots[slot]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatalf("filled bucket remainder=%+v", got)
	}

	player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 2}
	collected, used := engine.UsePowderSnowBucket(player.ID, placed, world.BlockPos{Y: 1})
	if !used || collected != placed || engine.GetBlock(placed.X, placed.Y, placed.Z) != inventory.ItemAir {
		t.Fatalf("powder snow collection=(%+v,%v), state=%d", collected, used, engine.GetBlock(placed.X, placed.Y, placed.Z))
	}
	if got := player.Inventory.Slots[slot]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatalf("remaining empty bucket stack=%+v", got)
	}
	foundFilledBucket := false
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemPowderSnowBucket && stack.Count == 1 {
			foundFilledBucket = true
			break
		}
	}
	if !foundFilledBucket {
		t.Fatal("powder snow bucket was not inserted into inventory")
	}
}

func TestPlayerPowderSnowBucketRejectsBlockedPlacement(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("powder-snow-bucket-blocked", [16]byte{}, Vec3{X: 8.5, Y: 66, Z: 8.5})
	clicked := world.BlockPos{X: 8, Y: 64, Z: 8}
	blocked := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(clicked.X, clicked.Y, clicked.Z, inventory.ItemStone)
	engine.SetBlock(blocked.X, blocked.Y, blocked.Z, inventory.ItemStone)
	slot := player.Inventory.SelectedHotbar
	player.Inventory.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
	if _, used := engine.UsePowderSnowBucket(player.ID, clicked, world.BlockPos{Y: 1}); used {
		t.Fatal("placed powder snow into a solid block")
	}
	if got := player.Inventory.Slots[slot]; got != (inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}) {
		t.Fatalf("blocked placement changed bucket: %+v", got)
	}
}

func TestPowderSnowFreezesPlayerUntilLeatherArmorIsWorn(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	player := engine.AddPlayer("powder-snow-freezing", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	engine.SetBlock(8, 64, 8, inventory.ItemPowderSnow)

	engine.tickPlayerContactEffectsLocked(player)
	if activeEffectIndex(player, inventory.EffectFreezing) < 0 {
		t.Fatal("powder snow did not apply the freezing effect")
	}
	for tick := 0; tick < 140; tick++ {
		engine.tickPlayerStatusEffectsLocked(player)
		engine.tickPlayerContactEffectsLocked(player)
	}
	if player.FreezingTicks != 140 {
		t.Fatalf("powder snow freeze meter=%d after 140 ticks, want 140", player.FreezingTicks)
	}
	for tick := 0; tick < 40; tick++ {
		engine.tickPlayerStatusEffectsLocked(player)
		engine.tickPlayerContactEffectsLocked(player)
	}
	if player.Health >= 20 {
		t.Fatalf("player did not take periodic freezing damage after reaching full freeze: health=%v", player.Health)
	}

	protected := engine.AddPlayer("powder-snow-leather-protection", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	protected.Inventory.Armor[0] = inventory.ItemStack{ItemID: inventory.ItemLeatherBoots, Count: 1}
	engine.tickPlayerContactEffectsLocked(protected)
	if activeEffectIndex(protected, inventory.EffectFreezing) >= 0 {
		t.Fatal("leather armor wearer received freezing effect in powder snow")
	}
}

func TestPowderSnowFreezesVulnerableMobsAndLeavesImmuneMobsAlone(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	engine.SetBlock(8, 64, 8, inventory.ItemPowderSnow)
	cow := engine.SpawnMob(MobCow, Vec3{X: 8.5, Y: 64, Z: 8.5})
	cow.IsIdle = true
	cow.WanderTicks = 1000
	for tick := 0; tick < 180; tick++ {
		cow.tickMobWithBlockReader(engine, engine.GetBlock)
	}
	if cow.FreezingTicks != 140 || cow.Health >= cow.MaxHealth {
		t.Fatalf("powder-snow cow freeze=%d health=%v, want full freeze and periodic damage", cow.FreezingTicks, cow.Health)
	}
	immune := engine.SpawnMob(MobFrostbite, Vec3{X: 8.5, Y: 64, Z: 8.5})
	immune.IsIdle = true
	immune.WanderTicks = 1000
	for tick := 0; tick < 180; tick++ {
		immune.tickMobWithBlockReader(engine, engine.GetBlock)
	}
	if immune.FreezingTicks != 0 {
		t.Fatalf("powder-snow frostbite freeze=%d, want immunity", immune.FreezingTicks)
	}
}

func TestLeatherBootsSupportPowderSnowAndAllowScaffoldMovement(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	engine.SetBlock(8, 64, 8, inventory.ItemPowderSnow)
	player := engine.AddPlayer("powder-snow-boots", [16]byte{}, Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.Inventory.Armor[0] = inventory.ItemStack{ItemID: inventory.ItemLeatherBoots, Count: 1}

	_, onGround, _ := engine.MovePlayerRelativeWithSneaking(player.ID, Vec3{X: 0.1, Y: 0, Z: 0}, 0, 0, false)
	if !onGround || player.Position.Y < 64.999 {
		t.Fatalf("leather boots did not support powder snow: pos=%+v grounded=%v", player.Position, onGround)
	}
	_, _, _ = engine.MovePlayerRelativeWithSneaking(player.ID, Vec3{Y: 0.2}, 0, 0, false)
	if player.Position.Y <= 65 {
		t.Fatalf("jump did not move player up through powder snow: y=%v", player.Position.Y)
	}
	player.Position = Vec3{X: 8.5, Y: 65, Z: 8.5}
	_, _, _ = engine.MovePlayerRelativeWithSneaking(player.ID, Vec3{Y: -0.2}, 0, 0, true)
	if player.Position.Y >= 65 {
		t.Fatalf("sneak did not let player descend into powder snow: y=%v", player.Position.Y)
	}
}

func TestFallingIntoPowderSnowResetsPlayerFallDistance(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	engine.SetBlock(8, 64, 8, inventory.ItemPowderSnow)
	player := engine.AddPlayer("powder-snow-fall-cushion", [16]byte{}, Vec3{X: 8.5, Y: 65, Z: 8.5})
	player.FallDistance = 18
	engine.MovePlayerRelative(player.ID, Vec3{Y: -0.3}, 0, 0)
	if player.Position.Y >= 65 || player.FallDistance != 0 {
		t.Fatalf("powder snow landing position=%v fall distance=%v, want entered snow with reset fall distance", player.Position, player.FallDistance)
	}
}
