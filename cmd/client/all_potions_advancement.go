package main

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
)

var allPotionAdvancementEffects = [...]string{
	inventory.EffectFireResistance,
	inventory.EffectInfested,
	inventory.EffectInvisibility,
	inventory.EffectJumpBoost,
	inventory.EffectNightVision,
	inventory.EffectOozing,
	inventory.EffectPoison,
	inventory.EffectRegeneration,
	inventory.EffectResistance,
	inventory.EffectSlowFalling,
	inventory.EffectSlowness,
	inventory.EffectSpeed,
	inventory.EffectStrength,
	inventory.EffectWaterBreathing,
	inventory.EffectWeakness,
	inventory.EffectWeaving,
	inventory.EffectWindCharged,
}

// recordAllPotionsAdvancement mirrors the Java challenge criterion: all 17
// potion effects must be active at the same time.
func (c *Client) recordAllPotionsAdvancement() {
	if c == nil || c.player == nil {
		return
	}
	for _, id := range allPotionAdvancementEffects {
		if clientEffectIndex(c.player, id) < 0 {
			return
		}
	}
	c.UnlockAdvancement("minecraft:nether/all_potions", "狂乱的鸡尾酒")
}
