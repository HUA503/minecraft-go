package sim

import (
	"reflect"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestDispenserDispensesOncePerRedstoneRisingEdge(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 2}
		return dispenser
	}) {
		t.Fatal("fill dispenser")
	}
	source := world.BlockPos{X: pos.X + 1, Y: pos.Y, Z: pos.Z}
	engine.SetBlock(source.X, source.Y, source.Z, inventory.LeverBlockState(0, 0, true))
	tick := func() {
		engine.Tick()
	}
	tick()
	if got := engine.DispenserSnapshot(pos).Slots[0].Count; got != 1 {
		t.Fatalf("slot after first trigger=%d, want 1", got)
	}
	if got := engine.GetItemDrops(); len(got) != 1 || got[0].ItemID != inventory.ItemStone || got[0].Count != 1 || got[0].Position.Z >= float64(pos.Z-1)+.5 || got[0].Position.Z < float64(pos.Z-1)+.2 {
		t.Fatalf("first dispenser output=%+v", got)
	}
	state := engine.GetBlock(pos.X, pos.Y, pos.Z)
	if _, triggered, ok := inventory.DispenserStateProperties(state); !ok || !triggered {
		t.Fatalf("dispenser state after trigger=%d, triggered=%t, valid=%t", state, triggered, ok)
	}
	tick()
	if len(engine.GetItemDrops()) != 1 || engine.DispenserSnapshot(pos).Slots[0].Count != 1 {
		t.Fatal("held power triggered dispenser more than once")
	}
	engine.SetBlock(source.X, source.Y, source.Z, inventory.LeverBlockState(0, 0, false))
	tick()
	if _, triggered, _ := inventory.DispenserStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); triggered {
		t.Fatal("dispenser did not clear triggered state after power ended")
	}
	engine.SetBlock(source.X, source.Y, source.Z, inventory.LeverBlockState(0, 0, true))
	tick()
	drops := engine.GetItemDrops()
	if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{}) || len(drops) != 1 || drops[0].Count != 2 {
		t.Fatalf("second rising edge did not dispense: slot=%+v drops=%+v", got, drops)
	}
}

func TestEmptyDispenserStillLatchesTriggerWithoutDroppingItems(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 4, Y: 65, Z: 4}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingEast, false))
	engine.SetBlock(pos.X, pos.Y, pos.Z+1, inventory.LeverBlockState(0, 0, true))
	engine.Tick()
	if _, triggered, ok := inventory.DispenserStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || !triggered || len(engine.GetItemDrops()) != 0 {
		t.Fatal("empty dispenser did not latch without producing output")
	}
}

func TestRestoreIndexesEmptyDispenserWithoutBlockEntityData(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	pos := world.BlockPos{X: 5, Y: 65, Z: 6}
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingSouth, false))
	engine.mu.Lock()
	err := engine.restoreChestsFromChunkLocked(0, chunk)
	engine.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if got := engine.DispenserSnapshot(pos); got != (inventory.DispenserBlockEntity{}) {
		t.Fatalf("restored empty dispenser=%+v", got)
	}
	if _, ok := engine.chests[ChestKey{Dimension: 0, Position: pos}]; !ok {
		t.Fatal("empty dispenser wasn't indexed for redstone ticking")
	}
}

func TestDispenserLaunchesWindChargeProjectile(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWindCharge, Count: 2}
		return dispenser
	}) {
		t.Fatal("fill dispenser")
	}
	engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
	engine.Tick()
	projectiles := engine.GetWindChargeProjectiles()
	if len(projectiles) != 1 || projectiles[0].OwnerID != 0 || projectiles[0].Velocity.Z >= 0 {
		t.Fatalf("dispenser wind-charge projectiles=%+v", projectiles)
	}
	got := engine.DispenserSnapshot(pos)
	if got.Slots[0].ItemID != inventory.ItemWindCharge || got.Slots[0].Count != 1 {
		t.Fatalf("dispenser inventory after launch=%+v", got)
	}
	if drops := engine.GetItemDrops(); len(drops) != 0 {
		t.Fatalf("wind charge was also ejected as an item: %+v", drops)
	}
}

func TestDispenserLaunchesArrowVariantsAsProjectiles(t *testing.T) {
	tipped := inventory.ItemStack{ItemID: inventory.ItemTippedArrow, Count: 2, Components: nbt.NewCompound()}
	potionContents := nbt.NewCompound()
	potionContents.Put("potion", &nbt.StringTag{Value: "minecraft:long_poison"})
	tipped.Components.Put("minecraft:potion_contents", potionContents)
	tests := []struct {
		name  string
		stack inventory.ItemStack
	}{
		{name: "arrow", stack: inventory.ItemStack{ItemID: inventory.ItemArrow, Count: 2}},
		{name: "spectral arrow", stack: inventory.ItemStack{ItemID: inventory.ItemSpectralArrow, Count: 2}},
		{name: "tipped arrow", stack: tipped},
	}
	for index, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			defer engine.CloseStorage()
			engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
			pos := world.BlockPos{X: 8, Y: 65, Z: 8}
			facing := inventory.PistonFacingNorth
			engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(facing, false))
			if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
				dispenser.Slots[index] = tc.stack
				return dispenser
			}) {
				t.Fatal("fill dispenser")
			}
			engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
			engine.Tick()

			projectiles := engine.GetArrowProjectiles()
			if len(projectiles) != 1 {
				t.Fatalf("arrow projectiles=%+v, want one", projectiles)
			}
			projectile := projectiles[0]
			if projectile.OwnerID != 0 || projectile.Recoverable || projectile.Stack.ItemID != tc.stack.ItemID || projectile.Stack.Count != 1 || projectile.Velocity.Z >= 0 {
				t.Fatalf("dispenser projectile=%+v, want non-recoverable %s launched north", projectile, tc.name)
			}
			if tc.stack.Components != nil && !reflect.DeepEqual(projectile.Stack.Components, tc.stack.Components) {
				t.Fatalf("tipped-arrow components=%v, want %v", projectile.Stack.Components, tc.stack.Components)
			}
			remaining := engine.DispenserSnapshot(pos).Slots[index]
			if remaining.Count != tc.stack.Count-1 || remaining.ItemID != tc.stack.ItemID {
				t.Fatalf("remaining dispenser stack=%+v, want %s x%d", remaining, tc.name, tc.stack.Count-1)
			}
			if drops := engine.GetItemDrops(); len(drops) != 0 {
				t.Fatalf("arrow was also dropped as an item: %+v", drops)
			}
		})
	}
}

func TestDispenserSpawnsSupportedMobFromSpawnEgg(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.ItemStack{ItemID: 11000, Count: 2} // Zombie spawn egg.
		return dispenser
	}) {
		t.Fatal("fill dispenser")
	}
	engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
	engine.Tick()
	mobs := engine.GetMobs()
	if len(mobs) != 1 || mobs[0].Type != MobZombie || mobs[0].Position.Z >= float64(pos.Z) {
		t.Fatalf("spawned dispenser mobs=%+v", mobs)
	}
	if got := engine.DispenserSnapshot(pos).Slots[0]; got.ItemID != 11000 || got.Count != 1 {
		t.Fatalf("dispenser inventory after spawn=%+v", got)
	}
	if drops := engine.GetItemDrops(); len(drops) != 0 {
		t.Fatalf("spawn egg also ejected as an item: %+v", drops)
	}
}

func TestDispenserLaunchesPotionWithItsComponents(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.PotionStack(inventory.ItemLingeringPotion, "minecraft:long_poison")
		return dispenser
	}) {
		t.Fatal("fill dispenser")
	}
	engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
	engine.Tick()
	projectiles := engine.GetSplashPotionProjectiles()
	if len(projectiles) != 1 || projectiles[0].ItemID != inventory.ItemLingeringPotion || projectiles[0].Potion != "minecraft:long_poison" || projectiles[0].Velocity.Z >= 0 {
		t.Fatalf("dispenser potion projectiles=%+v", projectiles)
	}
	got := engine.DispenserSnapshot(pos).Slots[0]
	if !got.IsEmpty() {
		t.Fatalf("dispenser potion slot after launch=%+v potion=%q", got, inventory.PotionType(got))
	}
	if drops := engine.GetItemDrops(); len(drops) != 0 {
		t.Fatalf("potion was also ejected as an item: %+v", drops)
	}
}

func TestDispenserPlacesWaterAndLavaBuckets(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bucket int32
		fluid  int32
	}{
		{name: "water", bucket: inventory.ItemWaterBucket, fluid: inventory.FluidBlockState(false, 0)},
		{name: "lava", bucket: inventory.ItemLavaBucket, fluid: inventory.FluidBlockState(true, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			defer engine.CloseStorage()
			engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
			pos := world.BlockPos{X: 8, Y: 65, Z: 8}
			engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
			if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
				dispenser.Slots[0] = inventory.ItemStack{ItemID: tc.bucket, Count: 1}
				return dispenser
			}) {
				t.Fatal("fill dispenser")
			}
			engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
			engine.Tick()
			target := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z - 1}
			if got := engine.GetBlock(target.X, target.Y, target.Z); got != tc.fluid {
				t.Fatalf("dispensed fluid state=%d, want %d", got, tc.fluid)
			}
			if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
				t.Fatalf("bucket remainder=%+v, want empty bucket", got)
			}
		})
	}
}

func TestDispenserKeepsFilledBucketWhenTargetIsBlocked(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
	engine.SetBlock(pos.X, pos.Y, pos.Z-1, inventory.ItemStone)
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWaterBucket, Count: 1}
		return dispenser
	}) {
		t.Fatal("fill dispenser")
	}
	engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
	engine.Tick()
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z-1); got != inventory.ItemStone {
		t.Fatalf("blocked target changed to %d", got)
	}
	if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemWaterBucket, Count: 1}) {
		t.Fatalf("failed bucket placement consumed bucket: %+v", got)
	}
}

func TestDispenserCollectsSourceWaterAndLava(t *testing.T) {
	for _, tc := range []struct {
		name         string
		fluid        int32
		filledBucket int32
	}{
		{name: "water", fluid: inventory.FluidBlockState(false, 0), filledBucket: inventory.ItemWaterBucket},
		{name: "lava", fluid: inventory.FluidBlockState(true, 0), filledBucket: inventory.ItemLavaBucket},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			defer engine.CloseStorage()
			engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
			pos := world.BlockPos{X: 8, Y: 65, Z: 8}
			target := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z - 1}
			engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
			engine.SetBlock(target.X, target.Y, target.Z, tc.fluid)
			if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
				dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
				return dispenser
			}) {
				t.Fatal("fill dispenser")
			}
			engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
			engine.Tick()
			if got := engine.GetBlock(target.X, target.Y, target.Z); got != inventory.ItemAir {
				t.Fatalf("collected source remains in world as state %d", got)
			}
			if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: tc.filledBucket, Count: 1}) {
				t.Fatalf("collected bucket=%+v, want item %d", got, tc.filledBucket)
			}
		})
	}
}

func TestDispenserPlacesAndCollectsPowderSnowBucket(t *testing.T) {
	t.Run("place", func(t *testing.T) {
		engine := NewEngine()
		defer engine.CloseStorage()
		engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
		pos := world.BlockPos{X: 8, Y: 65, Z: 8}
		target := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z - 1}
		engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
		if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
			dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
			return dispenser
		}) {
			t.Fatal("fill dispenser")
		}
		engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
		engine.Tick()
		if got := engine.GetBlock(target.X, target.Y, target.Z); got != inventory.ItemPowderSnow {
			t.Fatalf("placed powder snow state=%d", got)
		}
		if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
			t.Fatalf("bucket remainder=%+v, want empty bucket", got)
		}
	})

	t.Run("collect", func(t *testing.T) {
		engine := NewEngine()
		defer engine.CloseStorage()
		engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
		pos := world.BlockPos{X: 8, Y: 65, Z: 8}
		target := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z - 1}
		engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
		engine.SetBlock(target.X, target.Y, target.Z, inventory.ItemPowderSnow)
		if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
			dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
			return dispenser
		}) {
			t.Fatal("fill dispenser")
		}
		engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
		engine.Tick()
		if got := engine.GetBlock(target.X, target.Y, target.Z); got != inventory.ItemAir {
			t.Fatalf("collected powder snow remains in world as state %d", got)
		}
		if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}) {
			t.Fatalf("collected bucket=%+v", got)
		}
	})
}

func TestPowderSnowIsPassable(t *testing.T) {
	if IsSolidBlock(inventory.ItemPowderSnow) {
		t.Fatal("powder snow should not be a full collision block")
	}
	if got := BlockCollisionAABBs(inventory.ItemPowderSnow, 0, 64, 0); len(got) != 0 {
		t.Fatalf("powder snow collision boxes=%v, want none", got)
	}
}

func TestDispenserDoesNotCollectFlowingFluid(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	target := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z - 1}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
	flowing := inventory.FluidBlockState(false, 1)
	engine.SetBlock(target.X, target.Y, target.Z, flowing)
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
		return dispenser
	}) {
		t.Fatal("fill dispenser")
	}
	engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
	engine.Tick()
	if got := engine.GetBlock(target.X, target.Y, target.Z); got != flowing {
		t.Fatalf("flowing fluid changed from %d to %d", flowing, got)
	}
	if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatalf("flowing fluid was collected: %+v", got)
	}
}

func TestDispenserBucketTransfersFullCauldrons(t *testing.T) {
	for _, tc := range []struct {
		name      string
		item      int32
		cauldron  int32
		wantState int32
		wantItem  int32
	}{
		{"fill-water", inventory.ItemWaterBucket, inventory.ItemCauldron, inventory.CauldronBlockState(inventory.CauldronWater, 3), inventory.ItemBucket},
		{"fill-lava", inventory.ItemLavaBucket, inventory.ItemCauldron, inventory.CauldronBlockState(inventory.CauldronLava, 0), inventory.ItemBucket},
		{"fill-powder-snow", inventory.ItemPowderSnowBucket, inventory.ItemCauldron, inventory.CauldronBlockState(inventory.CauldronPowderSnow, 3), inventory.ItemBucket},
		{"collect-water", inventory.ItemBucket, inventory.CauldronBlockState(inventory.CauldronWater, 3), inventory.ItemCauldron, inventory.ItemWaterBucket},
		{"collect-lava", inventory.ItemBucket, inventory.CauldronBlockState(inventory.CauldronLava, 0), inventory.ItemCauldron, inventory.ItemLavaBucket},
		{"collect-powder-snow", inventory.ItemBucket, inventory.CauldronBlockState(inventory.CauldronPowderSnow, 3), inventory.ItemCauldron, inventory.ItemPowderSnowBucket},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := NewEngine()
			defer engine.CloseStorage()
			engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
			pos := world.BlockPos{X: 8, Y: 65, Z: 8}
			target := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z - 1}
			engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
			engine.SetBlock(target.X, target.Y, target.Z, tc.cauldron)
			if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
				dispenser.Slots[0] = inventory.ItemStack{ItemID: tc.item, Count: 1}
				return dispenser
			}) {
				t.Fatal("fill dispenser")
			}
			engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
			engine.Tick()
			if got := engine.GetBlock(target.X, target.Y, target.Z); got != tc.wantState {
				t.Fatalf("cauldron state=%d, want %d", got, tc.wantState)
			}
			if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: tc.wantItem, Count: 1}) {
				t.Fatalf("bucket after cauldron interaction=%+v, want item %d", got, tc.wantItem)
			}
		})
	}
}

func TestDispenserDoesNotDrainPartialCauldronWithBucket(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	engine.LoadGeneratedChunk(world.ChunkPos{}, world.NewChunk(world.ChunkPos{}))
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	target := world.BlockPos{X: pos.X, Y: pos.Y, Z: pos.Z - 1}
	partial := inventory.CauldronBlockState(inventory.CauldronWater, 2)
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.DispenserBlockState(inventory.PistonFacingNorth, false))
	engine.SetBlock(target.X, target.Y, target.Z, partial)
	if !engine.UpdateDispenser(pos, func(dispenser inventory.DispenserBlockEntity) inventory.DispenserBlockEntity {
		dispenser.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
		return dispenser
	}) {
		t.Fatal("fill dispenser")
	}
	engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.LeverBlockState(0, 0, true))
	engine.Tick()
	if got := engine.GetBlock(target.X, target.Y, target.Z); got != partial {
		t.Fatalf("partial cauldron changed from %d to %d", partial, got)
	}
	if got := engine.DispenserSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
		t.Fatalf("partial cauldron drained: %+v", got)
	}
}
