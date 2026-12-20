package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestInvisibilityReducesMobDetectionAndArmorWeakensIt(t *testing.T) {
	engine := NewEngine()
	engine.WorldTime = 13000
	engine.Difficulty = 2
	engine.SetBlock(0, 63, 0, inventory.ItemStone)
	player := engine.AddPlayer("invisible-player", [16]byte{}, Vec3{X: 3, Y: 64, Z: .5})
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectInvisibility, DurationTicks: 100}
	player.EffectCount = 1
	mob := engine.SpawnMob(MobZombie, Vec3{X: .5, Y: 64, Z: .5})
	if mob == nil {
		t.Fatal("could not create zombie")
	}

	mob.TickMob(engine)
	if mob.TargetPlayerID != 0 {
		t.Fatalf("unarmored invisible player was detected at 2.5 blocks: target=%d", mob.TargetPlayerID)
	}

	player.Inventory.Armor[3] = inventory.ItemStack{ItemID: inventory.ItemLeatherHelmet, Count: 1}
	player.Sneaking = true
	mob.TickMob(engine)
	if mob.TargetPlayerID != 0 {
		t.Fatalf("sneaking invisible player with one armor piece was detected at 2.5 blocks: target=%d", mob.TargetPlayerID)
	}
	player.Sneaking = false
	mob.TickMob(engine)
	if mob.TargetPlayerID != player.ID {
		t.Fatalf("one armor piece should allow detection at 2.5 blocks: target=%d mob=%+v players=%+v", mob.TargetPlayerID, mob, engine.GetPlayerList())
	}

	player.Inventory.Armor[3] = inventory.ItemStack{}
	player.Position.X = 5
	mob.TickMob(engine)
	if mob.TargetPlayerID != player.ID {
		t.Fatalf("detected invisible player should remain targeted within ordinary range: target=%d", mob.TargetPlayerID)
	}

	player.Position.X = 20
	mob.TickMob(engine)
	if mob.TargetPlayerID != 0 {
		t.Fatalf("mob retained target beyond ordinary range: target=%d", mob.TargetPlayerID)
	}
}

func TestClientDrivenPlayerSnapshotPublishesInvisibilityForMobAI(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("client-invisible-player", [16]byte{}, Vec3{X: 3, Y: 64, Z: .5})
	engine.SetPlayerClientDriven(player.ID, true)
	player.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:invisibility")
	if !engine.ConsumePotion(player.ID, 0) {
		t.Fatal("client-driven player could not drink invisibility potion")
	}

	players := engine.GetPlayerList()
	if len(players) != 1 || activeEffectIndex(&players[0], inventory.EffectInvisibility) < 0 {
		t.Fatalf("client-driven mob snapshot lost invisibility: %+v", players)
	}

	engine.mu.Lock()
	player.ActiveEffects[0].DurationTicks = 1
	engine.syncClientPlayerEffectsLocked(player)
	engine.tickPlayerStatusEffectsLocked(player)
	engine.mu.Unlock()
	players = engine.GetPlayerList()
	if len(players) != 1 || activeEffectIndex(&players[0], inventory.EffectInvisibility) >= 0 {
		t.Fatalf("expired invisibility remained in mob snapshot: %+v", players)
	}
}
