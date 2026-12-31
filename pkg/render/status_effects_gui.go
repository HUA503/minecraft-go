package render

import (
	"fmt"
	"strings"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

type statusEffectVisual struct {
	texture string
	name    string
}

var statusEffectVisuals = map[string]statusEffectVisual{
	"minecraft:absorption":             {"mob_effect/absorption.png", "伤害吸收"},
	"minecraft:bad_omen":               {"mob_effect/bad_omen.png", "不祥之兆"},
	"minecraft:blindness":              {"mob_effect/blindness.png", "失明"},
	"minecraft:breath_of_the_nautilus": {"mob_effect/breath_of_the_nautilus.png", "鹦鹉螺之息"},
	"minecraft:conduit_power":          {"mob_effect/conduit_power.png", "潮涌能量"},
	"minecraft:darkness":               {"mob_effect/darkness.png", "黑暗"},
	"minecraft:dolphins_grace":         {"mob_effect/dolphins_grace.png", "海豚的恩惠"},
	"minecraft:fire_resistance":        {"mob_effect/fire_resistance.png", "抗火"},
	"minecraft:freezing":               {"mob_effect/freezing.png", "冰冻"},
	"minecraft:glowing":                {"mob_effect/glowing.png", "发光"},
	"minecraft:haste":                  {"mob_effect/haste.png", "急迫"},
	"minecraft:health_boost":           {"mob_effect/health_boost.png", "生命提升"},
	"minecraft:hero_of_the_village":    {"mob_effect/hero_of_the_village.png", "村庄英雄"},
	"minecraft:hunger":                 {"mob_effect/hunger.png", "饥饿"},
	"minecraft:infested":               {"mob_effect/infested.png", "寄生"},
	"minecraft:invisibility":           {"mob_effect/invisibility.png", "隐身"},
	"minecraft:instant_damage":         {"mob_effect/instant_damage.png", "瞬间伤害"},
	"minecraft:instant_health":         {"mob_effect/instant_health.png", "瞬间治疗"},
	"minecraft:jump_boost":             {"mob_effect/jump_boost.png", "跳跃提升"},
	"minecraft:levitation":             {"mob_effect/levitation.png", "飘浮"},
	"minecraft:luck":                   {"mob_effect/luck.png", "幸运"},
	"minecraft:mining_fatigue":         {"mob_effect/mining_fatigue.png", "挖掘疲劳"},
	"minecraft:night_vision":           {"mob_effect/night_vision.png", "夜视"},
	"minecraft:nausea":                 {"mob_effect/nausea.png", "反胃"},
	"minecraft:oozing":                 {"mob_effect/oozing.png", "渗浆"},
	"minecraft:poison":                 {"mob_effect/poison.png", "中毒"},
	"minecraft:raid_omen":              {"mob_effect/raid_omen.png", "袭击之兆"},
	"minecraft:regeneration":           {"mob_effect/regeneration.png", "生命恢复"},
	"minecraft:resistance":             {"mob_effect/resistance.png", "抗性提升"},
	"minecraft:saturation":             {"mob_effect/saturation.png", "饱和"},
	"minecraft:slow_falling":           {"mob_effect/slow_falling.png", "缓降"},
	"minecraft:slowness":               {"mob_effect/slowness.png", "迟缓"},
	"minecraft:speed":                  {"mob_effect/speed.png", "速度"},
	"minecraft:strength":               {"mob_effect/strength.png", "力量"},
	"minecraft:trial_omen":             {"mob_effect/trial_omen.png", "试炼之兆"},
	"minecraft:unluck":                 {"mob_effect/unluck.png", "霉运"},
	"minecraft:weakness":               {"mob_effect/weakness.png", "虚弱"},
	"minecraft:water_breathing":        {"mob_effect/water_breathing.png", "水下呼吸"},
	"minecraft:weaving":                {"mob_effect/weaving.png", "盘丝"},
	"minecraft:wind_charged":           {"mob_effect/wind_charged.png", "蓄风"},
	"minecraft:wither":                 {"mob_effect/wither.png", "凋零"},
}

// DrawInventoryStatusEffects draws the vanilla inventory's right-side active
// effect list. x/y are framebuffer pixels; availableWidth is in GUI units.
func (fb *Framebuffer) DrawInventoryStatusEffects(effects []world.PlayerStatusEffect, x, y, availableWidth, scale int) {
	if !framebufferHasPixels(fb) || scale < 1 || availableWidth < 32 {
		return
	}
	visible := make([]struct {
		effect world.PlayerStatusEffect
		visual statusEffectVisual
		icon   *RawImage
	}, 0, len(effects))
	for _, effect := range effects {
		if effect.ID == "" || effect.DurationTicks <= 0 {
			continue
		}
		visual, ok := statusEffectVisuals[effect.ID]
		if !ok {
			continue
		}
		icon, ok := GetOfficialImage(visual.texture)
		if !ok {
			continue
		}
		visible = append(visible, struct {
			effect world.PlayerStatusEffect
			visual statusEffectVisual
			icon   *RawImage
		}{effect, visual, icon})
	}
	if len(visible) == 0 {
		return
	}
	spacing := 33
	if len(visible) > 5 {
		spacing = 132 / (len(visible) - 1)
	}
	textAllowed := availableWidth >= 120
	maxWidth := 32
	if textAllowed {
		maxWidth = availableWidth - 7
	}
	background, ok := GetOfficialImage("gui/sprites/container/inventory/effect_background.png")
	if !ok {
		return
	}
	for i, entry := range visible {
		rowY := y + i*spacing*scale
		width := 32
		if textAllowed {
			name := effectDisplayName(entry.visual.name, entry.effect.Amplifier)
			seconds := entry.effect.DurationTicks / 20
			duration := fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
			width = min(maxWidth, max(32+MeasureText5x7(name, scale)/scale+7, 32+MeasureText5x7(duration, scale)/scale+7))
		}
		drawNineSliceRawImage(fb, background, x, rowY, scale, width*scale, 32*scale, 4, true)
		fb.DrawRawImageScaled(x+7*scale, rowY+7*scale, scale, entry.icon)
		if width > 32 {
			name := effectDisplayName(entry.visual.name, entry.effect.Amplifier)
			seconds := entry.effect.DurationTicks / 20
			fb.DrawText5x7(x+32*scale, rowY+7*scale, name, 0xFFFFFFFF, scale)
			fb.DrawText5x7(x+32*scale, rowY+17*scale, fmt.Sprintf("%d:%02d", seconds/60, seconds%60), 0xFFAAAAAA, scale)
		}
	}
}

// DrawStatusEffectsHUD draws the active potion icons at the upper-right edge
// of the in-game HUD. Unknown effects are omitted until their vanilla icons
// are available; the remaining icons wrap into a second column on short viewports.
func (fb *Framebuffer) DrawStatusEffectsHUD(effects []world.PlayerStatusEffect) {
	if !framebufferHasPixels(fb) {
		return
	}
	scale := fb.CalculateGUIScale()
	if scale < 1 {
		return
	}
	type hudEffect struct {
		icon *RawImage
	}
	visible := make([]hudEffect, 0, len(effects))
	for _, effect := range effects {
		if effect.ID == "" || effect.DurationTicks <= 0 {
			continue
		}
		visual, ok := statusEffectVisuals[effect.ID]
		if !ok {
			continue
		}
		icon, ok := GetOfficialImage(visual.texture)
		if !ok {
			continue
		}
		visible = append(visible, hudEffect{icon: icon})
	}
	if len(visible) == 0 {
		return
	}
	const iconSize = 18
	const rowStep = 20
	rowsPerColumn := max(1, (fb.Height/scale-8)/rowStep)
	for index, effect := range visible {
		column := index / rowsPerColumn
		row := index % rowsPerColumn
		x := fb.Width - (iconSize+4+column*(iconSize+3))*scale
		y := (4 + row*rowStep) * scale
		if x < 0 || y+iconSize*scale > fb.Height {
			continue
		}
		fb.DrawRawImageScaled(x, y, scale, effect.icon)
	}
}

// DrawCreativeInventoryGUIWithEffects preserves the creative screen's search
// caret and saved-hotbar state while rendering the vanilla side panel.
func (fb *Framebuffer) DrawCreativeInventoryGUIWithEffects(inv *inventory.PlayerInventory, cursor inventory.ItemStack, category inventory.CreativeCategory, query string, scrollRow, mouseX, mouseY, searchCursor, searchAnchor int, searchFocused bool, presets inventory.CreativeHotbarPresets, effects []world.PlayerStatusEffect) {
	fb.DrawCreativeInventoryGUIWithSearchState(inv, cursor, category, query, scrollRow, mouseX, mouseY, searchCursor, searchAnchor, searchFocused, presets)
	if !framebufferHasPixels(fb) {
		return
	}
	scale, px, py := creativeGUIOrigin(fb.Width, fb.Height)
	x := px + (creativePanelW+2)*scale
	available := (fb.Width - x) / scale
	fb.DrawInventoryStatusEffects(effects, x, py, available, scale)
}

// DrawCraftingGUIWithEffects renders the normal inventory/crafting screen and
// the same right-side status panel shown by vanilla.
func (fb *Framebuffer) DrawCraftingGUIWithEffects(inv *inventory.PlayerInventory, craftGrid []inventory.ItemStack, craftResult inventory.ItemStack, is3x3 bool, cursorItem inventory.ItemStack, mouseX, mouseY int, effects []world.PlayerStatusEffect) {
	fb.DrawCraftingGUI(inv, craftGrid, craftResult, is3x3, cursorItem, mouseX, mouseY)
	if !framebufferHasPixels(fb) {
		return
	}
	scale := fb.CalculateGUIScale()
	panelW, panelH := 176, 166
	px := fb.Width/2 - panelW*scale/2
	py := fb.Height/2 - panelH*scale/2
	x := px + (panelW+2)*scale
	available := (fb.Width - x) / scale
	fb.DrawInventoryStatusEffects(effects, x, py, available, scale)
}

func effectDisplayName(name string, amplifier int) string {
	if amplifier <= 0 {
		return name
	}
	level := amplifier + 1
	if level <= 10 {
		return name + " " + []string{"", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X"}[level]
	}
	return name + " " + strings.Repeat("I", min(level, 16))
}
