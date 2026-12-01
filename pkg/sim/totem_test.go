package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestTotemOfUndyingPreventsLethalDamageFromEitherHand(t *testing.T) {
	for _, hand := range []string{"offhand", "mainhand"} {
		t.Run(hand, func(t *testing.T) {
			engine := NewEngine()
			player := engine.AddPlayer("totem", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
			player.Health = 2
			player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectPoison, DurationTicks: 100}
			player.EffectCount = 1
			player.Absorption = 4
			if hand == "offhand" {
				player.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemTotemOfUndying, Count: 1}
			} else {
				player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemTotemOfUndying, Count: 1}
			}
			engine.SetPlayerClientDriven(player.ID, true)

			engine.DamagePlayer(player.ID, 10, "fall")

			if !player.IsAlive || player.Health != 1 {
				t.Fatalf("lethal damage left player alive=%v health=%v, want alive at 1 HP", player.IsAlive, player.Health)
			}
			if hand == "offhand" && !player.Inventory.Offhand.IsEmpty() {
				t.Fatalf("offhand totem was not consumed: %+v", player.Inventory.Offhand)
			}
			if hand == "mainhand" && !player.Inventory.Slots[player.Inventory.SelectedHotbar].IsEmpty() {
				t.Fatalf("mainhand totem was not consumed: %+v", player.Inventory.Slots[player.Inventory.SelectedHotbar])
			}
			if player.EffectCount != 3 || player.ActiveEffects[0].ID != inventory.EffectRegeneration || player.ActiveEffects[0].DurationTicks != 900 || player.ActiveEffects[0].Amplifier != 1 {
				t.Fatalf("totem regeneration effect = %+v, count=%d", player.ActiveEffects[:player.EffectCount], player.EffectCount)
			}
			if player.ActiveEffects[1].ID != inventory.EffectFireResistance || player.ActiveEffects[1].DurationTicks != 800 ||
				player.ActiveEffects[2].ID != inventory.EffectAbsorption || player.ActiveEffects[2].DurationTicks != 100 || player.ActiveEffects[2].Amplifier != 1 || player.Absorption != 8 {
				t.Fatalf("totem effect set/absorption = %+v / %v", player.ActiveEffects[:player.EffectCount], player.Absorption)
			}
			if player.ActiveEffects[3].ID != "" {
				t.Fatalf("pre-existing poison was not cleared: %+v", player.ActiveEffects[:player.EffectCount])
			}
			players := engine.GetPlayerList()
			if len(players) != 1 || !players[0].IsAlive || players[0].Health != 1 || players[0].EffectCount != 3 {
				t.Fatalf("client-driven player snapshot did not receive totem state: %+v", players)
			}
			select {
			case event := <-engine.Events:
				if event.Type == "player_death" {
					t.Fatal("totem activation emitted a player_death event")
				}
			default:
			}
		})
	}
}

func TestTotemDoesNotPreventVoidDeathOrRemainConsumed(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("void", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Health = 1
	player.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemTotemOfUndying, Count: 1}

	engine.DamagePlayer(player.ID, 100, "void")

	if player.IsAlive || player.Health != 0 {
		t.Fatalf("void damage left player alive=%v health=%v, want dead", player.IsAlive, player.Health)
	}
	if player.Inventory.Offhand.ItemID != inventory.ItemTotemOfUndying || player.Inventory.Offhand.Count != 1 {
		t.Fatalf("void damage consumed totem: %+v", player.Inventory.Offhand)
	}
}
