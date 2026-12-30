package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestConduitFrameHas42UniquePositionsAndTierRadius(t *testing.T) {
	if got := len(conduitFrameOffsets); got != 42 {
		t.Fatalf("conduit frame positions = %d, want 42", got)
	}
	for _, tc := range []struct {
		blocks int
		want   float64
	}{{15, 0}, {16, 32}, {20, 32}, {21, 48}, {28, 64}, {35, 80}, {42, 96}} {
		if got := conduitRadius(tc.blocks); got != tc.want {
			t.Errorf("conduitRadius(%d) = %v, want %v", tc.blocks, got, tc.want)
		}
	}
}

func TestConduitPowerRequiresWaterFrameAndUnderwaterPlayer(t *testing.T) {
	e := NewEngine()
	center := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !e.SetBlockChecked(center.X, center.Y, center.Z, inventory.ItemConduit) {
		t.Fatal("could not place conduit")
	}
	for i := 0; i < 16; i++ {
		pos := conduitFrameOffsets[i]
		e.SetBlock(pos.X+center.X, pos.Y+center.Y, pos.Z+center.Z, 169)
	}
	for dy := int32(-1); dy <= 1; dy++ {
		for dz := int32(-1); dz <= 1; dz++ {
			for dx := int32(-1); dx <= 1; dx++ {
				if dx != 0 || dy != 0 || dz != 0 {
					e.SetBlock(center.X+dx, center.Y+dy, center.Z+dz, inventory.FluidBlockState(false, 0))
				}
			}
		}
	}
	player := e.AddPlayer("diver", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	e.SetBlock(8, 65, 8, inventory.FluidBlockState(false, 0))

	e.TickCount = 19
	e.Tick()
	if activeEffectIndex(player, inventory.EffectConduitPower) < 0 {
		t.Fatal("underwater player did not receive conduit power from a valid 16-block frame")
	}

	player.ActiveEffects = [world.MaxActiveStatusEffects]world.PlayerStatusEffect{}
	player.EffectCount = 0
	e.SetBlock(8, 65, 8, 0)
	e.TickCount = 39
	e.Tick()
	if activeEffectIndex(player, inventory.EffectConduitPower) >= 0 {
		t.Fatal("player above water received conduit power")
	}

	player.Position = Vec3{X: 8.5, Y: 64, Z: 8.5}
	e.SetBlock(8, 65, 8, inventory.FluidBlockState(false, 0))
	e.SetBlock(center.X+1, center.Y+1, center.Z+1, 0)
	player.ActiveEffects = [world.MaxActiveStatusEffects]world.PlayerStatusEffect{}
	player.EffectCount = 0
	e.TickCount = 59
	e.Tick()
	if activeEffectIndex(player, inventory.EffectConduitPower) >= 0 {
		t.Fatal("conduit powered without its six water neighbors")
	}
}

func TestConduitPowerPreventsDrowning(t *testing.T) {
	e := NewEngine()
	player := e.AddPlayer("diver", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	e.SetBlock(8, 65, 8, inventory.FluidBlockState(false, 0))
	player.Air = 12
	e.mu.Lock()
	e.addPlayerEffectLocked(player, inventory.FoodStatusEffect{ID: inventory.EffectConduitPower, DurationTicks: 40})
	e.tickPlayerAirLocked(player)
	e.mu.Unlock()
	if player.Air != 300 {
		t.Fatalf("air after conduit power = %d, want 300", player.Air)
	}
}

func TestFullConduitDamagesOnlyNearbyHostileMobsInWaterEveryTwoSeconds(t *testing.T) {
	e := NewEngine()
	center := world.BlockPos{X: 8, Y: 64, Z: 8}
	e.SetBlock(center.X, center.Y, center.Z, inventory.ItemConduit)
	for _, offset := range conduitFrameOffsets {
		e.SetBlock(center.X+offset.X, center.Y+offset.Y, center.Z+offset.Z, 169)
	}
	water := inventory.FluidBlockState(false, 0)
	for dy := int32(-1); dy <= 1; dy++ {
		for dz := int32(-1); dz <= 1; dz++ {
			for dx := int32(-1); dx <= 1; dx++ {
				if dx != 0 || dy != 0 || dz != 0 {
					e.SetBlock(center.X+dx, center.Y+dy, center.Z+dz, water)
				}
			}
		}
	}
	// Keep the nearby test target in a larger water pocket so its AI cannot
	// leave the conduit pulse's wet-target conditions between 2-second ticks.
	for y := int32(61); y <= 68; y++ {
		for z := int32(6); z <= 10; z++ {
			for x := int32(11); x <= 13; x++ {
				e.SetBlock(x, y, z, water)
			}
		}
	}
	nearPos := Vec3{X: 11.5, Y: 64.5, Z: 8.5}
	e.SetBlock(int32(nearPos.X), int32(nearPos.Y), int32(nearPos.Z), water)
	near := e.SpawnMob(MobZombie, nearPos)
	if near == nil {
		t.Fatal("could not spawn nearby zombie")
	}
	second := e.SpawnMob(MobSkeleton, Vec3{X: 9.5, Y: 64.5, Z: 8.5})
	if second == nil {
		t.Fatal("could not spawn second nearby hostile")
	}
	e.SetBlock(9, 64, 8, water)
	farPos := Vec3{X: 17.5, Y: 64.5, Z: 8.5}
	e.SetBlock(17, 63, 8, 1)
	e.SetBlock(int32(farPos.X), int32(farPos.Y), int32(farPos.Z), water)
	far := e.SpawnMob(MobSkeleton, farPos)
	if far == nil {
		t.Fatal("could not spawn far skeleton")
	}
	dryPos := Vec3{X: 15.5, Y: 64.5, Z: 8.5}
	e.SetBlock(15, 63, 8, 1)
	dry := e.SpawnMob(MobCreeper, dryPos)
	if dry == nil {
		t.Fatal("could not spawn dry creeper")
	}
	cow := e.SpawnMob(MobCow, Vec3{X: 10.5, Y: 64.5, Z: 10.5})
	if cow == nil {
		t.Fatal("could not spawn nearby cow")
	}
	e.TickCount = 39
	e.Tick()

	damagedCount := 0
	for _, mob := range []*MobEntity{near, second} {
		if mob.Health == mob.MaxHealth-4 {
			damagedCount++
		} else if mob.Health != mob.MaxHealth {
			t.Fatalf("near hostile health = %v, want unchanged or %v", mob.Health, mob.MaxHealth-4)
		}
	}
	if damagedCount != 1 {
		t.Fatalf("conduit damaged %d nearby hostiles, want exactly one", damagedCount)
	}
	if far.Health != far.MaxHealth {
		t.Fatalf("far skeleton health = %v, want unchanged", far.Health)
	}
	if dry.Health != dry.MaxHealth {
		t.Fatalf("dry creeper health = %v, want unchanged", dry.Health)
	}
	if cow.Health != cow.MaxHealth {
		t.Fatalf("near cow health = %v, want unchanged", cow.Health)
	}

	// Jump the clock to the final pre-pulse tick so mob AI randomness does not
	// make this timing test depend on where entities wander over two seconds.
	near.HurtTime = 0
	second.HurtTime = 0
	e.TickCount = 79
	e.mobMu.Lock()
	e.mu.Lock()
	e.tickConduitsLocked() // Tick 79 must not attack.
	e.mu.Unlock()
	e.mobMu.Unlock()
	secondPulseDamage := float32(0)
	for _, mob := range []*MobEntity{near, second} {
		secondPulseDamage += mob.MaxHealth - mob.Health
	}
	if secondPulseDamage != 4 {
		t.Fatalf("conduit damage before tick 80 = %v, want 4", secondPulseDamage)
	}
	e.TickCount = 80
	e.mobMu.Lock()
	e.mu.Lock()
	e.tickConduitsLocked() // Tick 80 is the second 40-tick pulse.
	e.mu.Unlock()
	e.mobMu.Unlock()
	secondPulseDamage = 0
	for _, mob := range []*MobEntity{near, second} {
		secondPulseDamage += mob.MaxHealth - mob.Health
	}
	if secondPulseDamage != 8 {
		t.Fatalf("total damage after second pulse = %v, want 8", secondPulseDamage)
	}
}
