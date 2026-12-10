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
			foundTotemEvent := false
			for len(engine.Events) > 0 {
				event := <-engine.Events
				if event.Type == "player_totem_used" && event.PlayerID == player.ID {
					foundTotemEvent = true
				}
			}
			if !foundTotemEvent {
				t.Fatal("totem activation did not emit its advancement event")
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

func TestShieldBlocksFrontalDamageButNotAttacksFromBehind(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		source     Vec3
		wantHealth float32
	}{
		{name: "front", source: Vec3{X: 0.5, Y: 65, Z: 2.5}, wantHealth: 20},
		{name: "behind", source: Vec3{X: 0.5, Y: 65, Z: -1.5}, wantHealth: 17},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			engine := NewEngine()
			player := engine.AddPlayer("shield", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
			player.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1}
			engine.SetPlayerClientDriven(player.ID, true)
			engine.SetPlayerShieldBlocking(player.ID, true)
			engine.DamagePlayerFrom(player.ID, 3, "zombie", testCase.source)

			if player.Health != testCase.wantHealth {
				t.Fatalf("health after %s attack = %v, want %v", testCase.name, player.Health, testCase.wantHealth)
			}
			if testCase.name == "front" && player.Inventory.Offhand.Damage != 1 {
				t.Fatalf("front block shield damage = %d, want 1", player.Inventory.Offhand.Damage)
			}
			players := engine.GetPlayerList()
			if len(players) != 1 || !players[0].ShieldBlocking {
				t.Fatalf("client snapshot lost shield blocking state: %+v", players)
			}
		})
	}
}

func TestShieldBreaksAtVanillaDurabilityAndCreativeDoesNotWear(t *testing.T) {
	t.Run("break", func(t *testing.T) {
		engine := NewEngine()
		player := engine.AddPlayer("shield-break", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
		player.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1, Damage: 335}
		engine.SetPlayerShieldBlocking(player.ID, true)
		engine.DamagePlayerFrom(player.ID, 3, "zombie", Vec3{X: 0.5, Y: 65, Z: 2.5})
		if !player.Inventory.Offhand.IsEmpty() || player.ShieldBlocking || player.Health != 20 {
			t.Fatalf("last blocked hit did not break shield safely: offhand=%+v blocking=%v health=%v", player.Inventory.Offhand, player.ShieldBlocking, player.Health)
		}
		engine.DamagePlayerFrom(player.ID, 3, "zombie", Vec3{X: 0.5, Y: 65, Z: 2.5})
		if player.Health != 17 {
			t.Fatalf("damage remained blocked after shield broke: health=%v, want 17", player.Health)
		}
	})

	t.Run("creative", func(t *testing.T) {
		engine := NewEngine()
		player := engine.AddPlayer("creative-shield", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
		player.GameMode = 1
		player.Inventory.Offhand = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1, Damage: 12}
		engine.SetPlayerShieldBlocking(player.ID, true)
		engine.DamagePlayerFrom(player.ID, 3, "zombie", Vec3{X: 0.5, Y: 65, Z: 2.5})
		if got := player.Inventory.Offhand.Damage; got != 12 {
			t.Fatalf("creative shield damage = %d, want unchanged 12", got)
		}
	})
}

func TestShieldBlockingRequiresShieldStillInHand(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("shield-removed", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemShield, Count: 1}
	engine.SetPlayerShieldBlocking(player.ID, true)
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{}
	engine.DamagePlayerFrom(player.ID, 3, "zombie", Vec3{X: 0.5, Y: 65, Z: 2.5})
	if player.Health != 17 {
		t.Fatalf("damage was blocked after shield left the hand: health=%v, want 17", player.Health)
	}
	if player.ShieldBlocking {
		t.Fatal("stale shield blocking state remained set after the held shield was removed")
	}
}
