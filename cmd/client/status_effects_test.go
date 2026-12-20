package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/sim"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestPlayerEffectsForHUDClampsInvalidEffectCount(t *testing.T) {
	player := &sim.PlayerEntity{}
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectJumpBoost, DurationTicks: 80}
	player.EffectCount = len(player.ActiveEffects) + 1
	if got := playerEffectsForHUD(player); len(got) != len(player.ActiveEffects) {
		t.Fatalf("HUD effect snapshot length = %d, want clamp to %d", len(got), len(player.ActiveEffects))
	}
	player.EffectCount = -1
	if got := playerEffectsForHUD(player); len(got) != 0 {
		t.Fatalf("HUD effect snapshot for negative count has %d effects, want 0", len(got))
	}
	if got := playerEffectsForHUD(nil); got != nil {
		t.Fatalf("nil player HUD effect snapshot = %#v, want nil", got)
	}
}

func TestJumpBoostAndWeaknessAffectPlayerCombat(t *testing.T) {
	player := &sim.PlayerEntity{}
	if got := playerJumpVelocity(player); got != 8.4 {
		t.Fatalf("base jump velocity = %v, want 8.4", got)
	}
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectJumpBoost, DurationTicks: 80}
	player.EffectCount = 1
	if got := playerJumpVelocity(player); got != 10.4 {
		t.Fatalf("Jump Boost I velocity = %v, want 10.4", got)
	}
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectJumpBoost, DurationTicks: 80, Amplifier: 1}
	if got := playerJumpVelocity(player); got != 12.4 {
		t.Fatalf("Jump Boost II velocity = %v, want 12.4", got)
	}

	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectWeakness, DurationTicks: 80}
	if got := applyWeaknessDamage(player, 7); got != 3 {
		t.Fatalf("Weakness I reduced 7 damage to %v, want 3", got)
	}
	if got := applyWeaknessDamage(player, 1); got != 0 {
		t.Fatalf("Weakness I left bare-hand damage at %v, want 0", got)
	}
	player.ActiveEffects[0].DurationTicks = 0
	if got := applyWeaknessDamage(player, 7); got != 7 {
		t.Fatalf("expired Weakness affected damage: %v", got)
	}
}

func TestStrengthPotionIncreasesPlayerAttackDamage(t *testing.T) {
	player := &sim.PlayerEntity{}
	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectStrength, DurationTicks: 100}
	player.EffectCount = 1
	if got := applyStrengthDamage(player, 7); got != 10 {
		t.Fatalf("Strength I raised 7 damage to %v, want 10", got)
	}
	player.ActiveEffects[0].Amplifier = 1
	if got := applyStrengthDamage(player, 7); got != 13 {
		t.Fatalf("Strength II raised 7 damage to %v, want 13", got)
	}
	player.ActiveEffects[0].DurationTicks = 0
	if got := applyStrengthDamage(player, 7); got != 7 {
		t.Fatalf("expired Strength raised damage to %v", got)
	}
}
