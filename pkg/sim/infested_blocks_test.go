package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestInfestedBlockReleasesSilverfishOutsideCreative(t *testing.T) {
	definition, ok := inventory.ExtendedBlockByName("minecraft:infested_stone")
	if !ok {
		t.Fatal("infested stone definition is missing")
	}
	for _, creative := range []bool{false, true} {
		name := "survival"
		if creative {
			name = "creative"
		}
		t.Run(name, func(t *testing.T) {
			engine := NewEngine()
			player := engine.AddPlayer("infested-test", [16]byte{}, Vec3{X: 8.5, Y: 66, Z: 8.5})
			if creative {
				player.GameMode = 1
			}
			pos := world.BlockPos{X: 8, Y: 65, Z: 8}
			engine.SetBlock(pos.X, pos.Y, pos.Z, definition.RuntimeID)
			if dropped, _ := engine.BreakBlockWithTool(player.ID, pos, inventory.ItemAir); dropped != inventory.ItemAir {
				t.Fatalf("infested block drop = %d, want no drop", dropped)
			}
			if engine.GetBlock(pos.X, pos.Y, pos.Z) != inventory.ItemAir {
				t.Fatal("infested block was not removed")
			}
			mobs := engine.GetMobs()
			if creative {
				if len(mobs) != 0 {
					t.Fatalf("creative break released mobs: %+v", mobs)
				}
				return
			}
			if len(mobs) != 1 || mobs[0].Type != MobSilverfish || mobs[0].Health != 8 || mobs[0].Position != (Vec3{X: 8.5, Y: 65, Z: 8.5}) {
				t.Fatalf("survival break mobs = %+v, want one silverfish at block center", mobs)
			}
		})
	}
}

func TestInfestedBlockDoesNotReleaseSilverfishOnPeaceful(t *testing.T) {
	definition, _ := inventory.ExtendedBlockByName("minecraft:infested_deepslate")
	engine := NewEngine()
	engine.Difficulty = 0
	pos := world.BlockPos{X: 8, Y: 65, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, definition.RuntimeID)
	engine.BreakBlock(0, pos)
	if mobs := engine.GetMobs(); len(mobs) != 0 {
		t.Fatalf("peaceful break released mobs: %+v", mobs)
	}
}

func TestSilverfishCallsNearbyInfestedBlocksForHelp(t *testing.T) {
	engine := NewEngine()
	silverfish := engine.SpawnMob(MobSilverfish, Vec3{X: 8.5, Y: 65, Z: 8.5})
	stone, ok := inventory.ExtendedBlockByName("minecraft:infested_stone")
	if !ok {
		t.Fatal("infested stone definition is missing")
	}
	deepslate, ok := inventory.ExtendedBlockByName("minecraft:infested_deepslate")
	if !ok {
		t.Fatal("infested deepslate definition is missing")
	}
	engine.SetBlock(10, 65, 8, stone.RuntimeID)
	engine.SetBlock(8, 68, 8, deepslate.RuntimeID)
	if _, killed := engine.DamageMob(silverfish.ID, 1); killed {
		t.Fatal("silverfish died from a one-point hit")
	}
	if got := engine.GetBlock(10, 65, 8); got != inventory.ItemStone {
		t.Fatalf("infested stone host after call for help = %d, want stone (%d)", got, inventory.ItemStone)
	}
	deepslateHostID, ok := inventory.ItemIDByRegistryName("minecraft:deepslate")
	if !ok {
		t.Fatal("deepslate host definition is missing")
	}
	if got := engine.GetBlock(8, 68, 8); got != deepslateHostID {
		t.Fatalf("infested deepslate host after call for help = %d, want deepslate (%d)", got, deepslateHostID)
	}
	mobs := engine.GetMobs()
	if len(mobs) != 3 {
		t.Fatalf("silverfish call for help left %d mobs, want original and two released: %+v", len(mobs), mobs)
	}
}

func TestMobGriefingDisablesSilverfishCallForHelp(t *testing.T) {
	engine := NewEngine()
	engine.MobGriefing = false
	silverfish := engine.SpawnMob(MobSilverfish, Vec3{X: 8.5, Y: 65, Z: 8.5})
	infested, ok := inventory.ExtendedBlockByName("minecraft:infested_stone")
	if !ok {
		t.Fatal("infested stone definition is missing")
	}
	pos := world.BlockPos{X: 9, Y: 65, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, infested.RuntimeID)
	if _, killed := engine.DamageMob(silverfish.ID, 1); killed {
		t.Fatal("silverfish died from a one-point hit")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != infested.RuntimeID {
		t.Fatalf("infested block changed with mobGriefing disabled: %d", got)
	}
	if mobs := engine.GetMobs(); len(mobs) != 1 {
		t.Fatalf("mobGriefing disabled call for help left %d mobs", len(mobs))
	}
}

func TestSilverfishKilledInOneHitDoesNotCallForHelp(t *testing.T) {
	engine := NewEngine()
	silverfish := engine.SpawnMob(MobSilverfish, Vec3{X: 8.5, Y: 65, Z: 8.5})
	infested, ok := inventory.ExtendedBlockByName("minecraft:infested_stone")
	if !ok {
		t.Fatal("infested stone definition is missing")
	}
	pos := world.BlockPos{X: 9, Y: 65, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, infested.RuntimeID)
	if _, killed := engine.DamageMob(silverfish.ID, silverfish.Health); !killed {
		t.Fatal("lethal hit did not kill silverfish")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != infested.RuntimeID {
		t.Fatalf("nearby infested block after one-hit kill = %d, want unchanged %d", got, infested.RuntimeID)
	}
	if mobs := engine.GetMobs(); len(mobs) != 0 {
		t.Fatalf("one-hit kill released extra mobs: %+v", mobs)
	}
}

func TestIdleSilverfishInfestsAdjacentHostOnlyWhenMobGriefingEnabled(t *testing.T) {
	for _, mobGriefing := range []bool{true, false} {
		name := "enabled"
		if !mobGriefing {
			name = "disabled"
		}
		t.Run(name, func(t *testing.T) {
			engine := NewEngine()
			engine.MobGriefing = mobGriefing
			engine.SetBlock(8, 64, 8, inventory.ItemStone)
			mob := engine.SpawnMob(MobSilverfish, Vec3{X: 8.5, Y: 65, Z: 8.5})
			mob.WanderTicks = 1
			engine.Tick()
			infested, ok := inventory.ExtendedBlockByName("minecraft:infested_stone")
			if !ok {
				t.Fatal("infested stone definition is missing")
			}
			if mobGriefing {
				if got := engine.GetBlock(8, 64, 8); got != infested.RuntimeID {
					t.Fatalf("host block after idle silverfish = %d, want infested stone %d", got, infested.RuntimeID)
				}
				if len(engine.GetMobs()) != 0 {
					t.Fatal("silverfish remained after hiding inside a block")
				}
			} else {
				if got := engine.GetBlock(8, 64, 8); got != inventory.ItemStone {
					t.Fatalf("host block changed with mobGriefing disabled: %d", got)
				}
				if len(engine.GetMobs()) != 1 {
					t.Fatal("silverfish disappeared while mobGriefing was disabled")
				}
			}
		})
	}
}

func TestSilverfishMobIdentityAndHostileAI(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 13000
	player := engine.AddPlayer("silverfish-ai-test", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	mob := NewMobEntity(1, MobSilverfish, Vec3{X: 1.3, Y: 64, Z: 0.5})
	radius, height := mobMovementDimensions(MobSilverfish)
	if mob.Type.String() != "Silverfish" || radius != 0.2 || height != 0.3 {
		t.Fatalf("silverfish defaults are invalid: type=%q size=%v/%v", mob.Type, radius, height)
	}
	mob.TickMob(engine)
	if !mob.IsMoving || mob.Velocity.X >= 0 || mob.AttackCooldown == 0 || player.Health >= 20 {
		t.Fatalf("silverfish failed to pursue and attack nearby player: mob=%+v player health=%v", mob, player.Health)
	}
	encoded, err := mobEntityNBT(mob)
	if err != nil {
		t.Fatalf("encode silverfish: %v; mob=%+v valid=%v", err, mob, validMobState(mob))
	}
	if encoded.GetString("id") != "minecraft:silverfish" {
		t.Fatalf("silverfish registry id = %q", encoded.GetString("id"))
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded.Type != MobSilverfish {
		t.Fatalf("decode silverfish = mob=%+v recognized=%v err=%v", decoded, recognized, err)
	}
	if drops := mob.DeathDrops(); len(drops) != 0 {
		t.Fatalf("silverfish drops = %+v, want none", drops)
	}
}
