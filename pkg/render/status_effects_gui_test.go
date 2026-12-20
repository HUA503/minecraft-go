package render

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestInventoryStatusEffectAssetsAndPanel(t *testing.T) {
	for _, path := range []string{
		"gui/sprites/container/inventory/effect_background.png",
		"gui/sprites/container/inventory/effect_background_ambient.png",
		"mob_effect/wither.png",
		"mob_effect/poison.png",
		"mob_effect/blindness.png",
		"mob_effect/jump_boost.png",
		"mob_effect/night_vision.png",
		"mob_effect/saturation.png",
		"mob_effect/weakness.png",
	} {
		if _, ok := GetOfficialImage(path); !ok {
			t.Fatalf("missing vanilla status-effect asset %q", path)
		}
	}
	fb := NewFramebuffer(300, 120)
	for i := range fb.Color {
		fb.Color[i] = 0xFF202020
	}
	fb.DrawInventoryStatusEffects([]world.PlayerStatusEffect{{ID: "minecraft:wither", DurationTicks: 20 * 95, Amplifier: 1}}, 10, 10, 140, 1)
	changed := 0
	for _, pixel := range fb.Color {
		if pixel != 0xFF202020 {
			changed++
		}
	}
	if changed < 250 {
		t.Fatalf("status-effect panel did not draw its background, icon and labels: changed pixels=%d", changed)
	}
}

func TestSuspiciousStewStatusEffectsHaveOfficialIconsAndPanelEntries(t *testing.T) {
	for _, effect := range []string{
		"minecraft:fire_resistance", "minecraft:blindness", "minecraft:saturation",
		"minecraft:jump_boost", "minecraft:night_vision", "minecraft:weakness", "minecraft:nausea",
	} {
		visual, ok := statusEffectVisuals[effect]
		if !ok {
			t.Errorf("status effect %s has no inventory-panel visual", effect)
			continue
		}
		if _, ok := GetOfficialImage(visual.texture); !ok {
			t.Errorf("status effect %s official icon %q is missing", effect, visual.texture)
		}
	}
	fb := NewFramebuffer(360, 100)
	for i := range fb.Color {
		fb.Color[i] = 0xFF202020
	}
	effects := []world.PlayerStatusEffect{
		{ID: "minecraft:fire_resistance", DurationTicks: 80},
		{ID: "minecraft:blindness", DurationTicks: 160},
		{ID: "minecraft:saturation", DurationTicks: 7},
		{ID: "minecraft:jump_boost", DurationTicks: 120},
		{ID: "minecraft:night_vision", DurationTicks: 100},
		{ID: "minecraft:weakness", DurationTicks: 180},
		{ID: "minecraft:nausea", DurationTicks: 140},
	}
	fb.DrawInventoryStatusEffects(effects, 10, 10, 340, 1)
	changed := 0
	for _, pixel := range fb.Color {
		if pixel != 0xFF202020 {
			changed++
		}
	}
	if changed < 7*100 {
		t.Fatalf("effect panel rendered too few pixels for the supported stew effects: %d", changed)
	}
}

func TestImplementedPotionEffectsHaveOfficialIconsAndPanelEntries(t *testing.T) {
	effects := []string{
		"minecraft:invisibility", "minecraft:slow_falling", "minecraft:water_breathing",
		"minecraft:speed", "minecraft:slowness", "minecraft:strength",
	}
	for _, id := range effects {
		visual, ok := statusEffectVisuals[id]
		if !ok {
			t.Errorf("status effect %s has no inventory-panel visual", id)
			continue
		}
		icon, ok := GetOfficialImage(visual.texture)
		if !ok {
			t.Errorf("status effect %s official icon %q is missing", id, visual.texture)
			continue
		}
		if icon.Width != 18 || icon.Height != 18 {
			t.Errorf("status effect %s icon has dimensions %dx%d, want 18x18", id, icon.Width, icon.Height)
		}
	}
	fb := NewFramebuffer(420, 240)
	for i := range fb.Color {
		fb.Color[i] = 0xFF202020
	}
	active := make([]world.PlayerStatusEffect, 0, len(effects))
	for _, id := range effects {
		active = append(active, world.PlayerStatusEffect{ID: id, DurationTicks: 20 * 95})
	}
	fb.DrawInventoryStatusEffects(active, 10, 10, 400, 1)
	changed := 0
	for _, pixel := range fb.Color {
		if pixel != 0xFF202020 {
			changed++
		}
	}
	if changed < len(effects)*200 {
		t.Fatalf("implemented potion effects did not all render in the inventory panel: changed pixels=%d", changed)
	}
}

func TestInventoryStatusEffectPanelHonorsNarrowSpaceAndUnknownEffects(t *testing.T) {
	base := NewFramebuffer(100, 80)
	for i := range base.Color {
		base.Color[i] = 0xFF202020
	}
	unchanged := append([]uint32(nil), base.Color...)
	base.DrawInventoryStatusEffects([]world.PlayerStatusEffect{
		{ID: "minecraft:wither", DurationTicks: 200},
		{ID: "minecraft:not_implemented", DurationTicks: 200},
	}, 20, 10, 31, 1)
	for i, pixel := range base.Color {
		if pixel != unchanged[i] {
			t.Fatalf("panel rendered when vanilla has less than 32 logical pixels: pixel %d changed", i)
		}
	}
	base.DrawInventoryStatusEffects([]world.PlayerStatusEffect{{ID: "minecraft:not_implemented", DurationTicks: 200}}, 20, 10, 80, 1)
	for i, pixel := range base.Color {
		if pixel != unchanged[i] {
			t.Fatalf("unsupported effect rendered a placeholder: pixel %d changed", i)
		}
	}
}
