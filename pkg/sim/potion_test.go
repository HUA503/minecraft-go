package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestDrinkWaterBottleAtFullHungerReturnsGlassBottle(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("drink-water-potion", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.Hunger = 20
	player.Inventory.Slots[0] = inventory.CreativeStackFromItem(inventory.CreativeItem{ID: inventory.ItemWaterPotion}, 1)
	if !engine.ConsumePotion(player.ID, 0) {
		t.Fatal("water bottle could not be consumed at full hunger")
	}
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemGlassBottle || got.Count != 1 {
		t.Fatalf("survival remainder=%+v, want one glass bottle", got)
	}
	if player.Hunger != 20 || player.EffectCount != 0 {
		t.Fatalf("water bottle unexpectedly changed hunger/effects: hunger=%d effects=%+v", player.Hunger, player.ActiveEffects[:player.EffectCount])
	}
	foundDrinkEvent := false
	for {
		select {
		case event := <-engine.Events:
			if event.Type == "player_drink" && event.PlayerID == player.ID && event.BlockID == inventory.ItemWaterPotion {
				foundDrinkEvent = true
			}
		default:
			if !foundDrinkEvent {
				t.Fatal("water bottle did not emit a player_drink event")
			}
			return
		}
	}
}

func TestDrinkPotionAppliesPotionComponentEffectAndCreativeKeepsBottle(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("drink-healing-potion", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.Health = 8
	player.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:strong_healing")
	if !engine.ConsumePotion(player.ID, 0) || player.Health != 16 {
		t.Fatalf("strong healing potion result: used stack=%+v health=%v", player.Inventory.Slots[0], player.Health)
	}
	if player.Inventory.Slots[0].ItemID != inventory.ItemGlassBottle {
		t.Fatalf("survival healing remainder=%+v", player.Inventory.Slots[0])
	}

	creative := NewEngine()
	creativePlayer := creative.AddPlayer("creative-drink-potion", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	creativePlayer.GameMode = 1
	creativePlayer.Health = 8
	creativePlayer.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:healing")
	if !creative.ConsumePotion(creativePlayer.ID, 0) || creativePlayer.Health != 12 {
		t.Fatalf("creative healing result: used stack=%+v health=%v", creativePlayer.Inventory.Slots[0], creativePlayer.Health)
	}
	if got := creativePlayer.Inventory.Slots[0]; got.ItemID != inventory.ItemWaterPotion || inventory.PotionType(got) != "minecraft:healing" {
		t.Fatalf("creative drink changed potion stack: %+v", got)
	}
}

func TestDrinkPotionRejectsUnknownPayloadWithoutConsuming(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("drink-unknown-potion", [16]byte{}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.Inventory.Slots[0] = inventory.PotionStack(inventory.ItemWaterPotion, "minecraft:not_real")
	if engine.ConsumePotion(player.ID, 0) {
		t.Fatal("unknown potion payload was consumed")
	}
	if got := player.Inventory.Slots[0]; got.ItemID != inventory.ItemWaterPotion || inventory.PotionType(got) != "minecraft:not_real" {
		t.Fatalf("invalid potion changed during rejection: %+v", got)
	}
}
