package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestLargeSlimeSplitsAndSmallSlimeDropsSlimeballs(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	large := engine.SpawnMob(MobSlime, Vec3{X: 8.5, Y: 65, Z: 8.5})
	if large == nil || large.SlimeSize != 4 {
		t.Fatalf("spawned slime=%+v, want size four", large)
	}
	if _, killed := engine.DamageMob(large.ID, large.Health); !killed {
		t.Fatal("large slime survived lethal damage")
	}
	children := engine.GetMobs()
	if len(children) < 2 || len(children) > 4 {
		t.Fatalf("large slime split into %d children, want 2..4", len(children))
	}
	for _, child := range children {
		if child.Type != MobSlime || child.SlimeSize != 2 || child.MaxHealth != 4 || child.Health != 4 {
			t.Fatalf("split child=%+v, want size two with four health", child)
		}
	}
	if len(engine.GetItemDrops()) != 0 {
		t.Fatalf("large slime produced drops: %+v", engine.GetItemDrops())
	}
	if _, killed := engine.DamageMob(children[0].ID, children[0].Health); !killed {
		t.Fatal("size-two slime survived lethal damage")
	}
	children = engine.GetMobs()
	foundSmall := false
	for _, child := range children {
		if child.SlimeSize == 1 {
			foundSmall = true
		}
	}
	if !foundSmall {
		t.Fatalf("size-two slime did not split into small slimes: %+v", children)
	}
	var small MobEntity
	for _, child := range children {
		if child.SlimeSize == 1 {
			small = child
			break
		}
	}
	engine.randomTickState = 17 // The deterministic world RNG's next value produces two slimeballs.
	if _, killed := engine.DamageMob(small.ID, small.Health); !killed {
		t.Fatal("small slime survived lethal damage")
	}
	for _, drop := range engine.GetItemDrops() {
		if drop.ItemID == inventory.ItemSlimeBall && drop.Count >= 1 && drop.Count <= 2 {
			return
		}
	}
	t.Fatalf("small slime drops=%+v, want 1..2 slimeballs", engine.GetItemDrops())
}

func TestSlimeHopsTowardAndAttacksNearbyPlayer(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player := engine.AddPlayer("slime target", [16]byte{}, Vec3{X: 1.5, Y: 64, Z: 0.5})
	slime := engine.SpawnMob(MobSlime, Vec3{X: 0.5, Y: 64, Z: 0.5})
	if slime == nil {
		t.Fatal("failed to spawn slime")
	}
	slime.WanderTicks = 1
	before := player.Health
	slime.tickSlimeAI(engine, player, 1, engine.GetBlock)
	if slime.Velocity.X <= 0 || slime.Velocity.Y <= 0 {
		t.Fatalf("slime velocity=%+v, want jump toward +X", slime.Velocity)
	}
	if player.Health >= before || slime.AttackCooldown == 0 {
		t.Fatalf("slime attack health=%v cooldown=%d, want damage and cooldown", player.Health, slime.AttackCooldown)
	}
}
