package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
)

type potionDrinkProperties struct {
	effect      inventory.FoodStatusEffect
	extraEffect inventory.FoodStatusEffect
	instantHeal int
	instantHarm int
	noEffect    bool
}

// drinkablePotionProperties covers drinkable vanilla potion types whose
// effects are represented by the current player simulation. Durations are in
// simulation ticks, matching 20 ticks per second.
var drinkablePotionProperties = map[string]potionDrinkProperties{
	"minecraft:water":             {noEffect: true},
	"minecraft:mundane":           {noEffect: true},
	"minecraft:thick":             {noEffect: true},
	"minecraft:awkward":           {noEffect: true},
	"minecraft:healing":           {instantHeal: 4},
	"minecraft:strong_healing":    {instantHeal: 8},
	"minecraft:harming":           {instantHarm: 6},
	"minecraft:strong_harming":    {instantHarm: 12},
	"minecraft:poison":            {effect: inventory.FoodStatusEffect{ID: inventory.EffectPoison, DurationTicks: 900}},
	"minecraft:long_poison":       {effect: inventory.FoodStatusEffect{ID: inventory.EffectPoison, DurationTicks: 1800}},
	"minecraft:strong_poison":     {effect: inventory.FoodStatusEffect{ID: inventory.EffectPoison, DurationTicks: 432, Amplifier: 1}},
	"minecraft:regeneration":      {effect: inventory.FoodStatusEffect{ID: inventory.EffectRegeneration, DurationTicks: 900}},
	"minecraft:long_regeneration": {effect: inventory.FoodStatusEffect{ID: inventory.EffectRegeneration, DurationTicks: 1800}},
	"minecraft:strong_regeneration": {effect: inventory.FoodStatusEffect{
		ID: inventory.EffectRegeneration, DurationTicks: 450, Amplifier: 1,
	}},
	"minecraft:fire_resistance":      {effect: inventory.FoodStatusEffect{ID: inventory.EffectFireResistance, DurationTicks: 3600}},
	"minecraft:long_fire_resistance": {effect: inventory.FoodStatusEffect{ID: inventory.EffectFireResistance, DurationTicks: 9600}},
	"minecraft:weakness":             {effect: inventory.FoodStatusEffect{ID: inventory.EffectWeakness, DurationTicks: 1800}},
	"minecraft:long_weakness":        {effect: inventory.FoodStatusEffect{ID: inventory.EffectWeakness, DurationTicks: 4800}},
	"minecraft:night_vision":         {effect: inventory.FoodStatusEffect{ID: inventory.EffectNightVision, DurationTicks: 3600}},
	"minecraft:long_night_vision":    {effect: inventory.FoodStatusEffect{ID: inventory.EffectNightVision, DurationTicks: 9600}},
	"minecraft:leaping":              {effect: inventory.FoodStatusEffect{ID: inventory.EffectJumpBoost, DurationTicks: 3600}},
	"minecraft:long_leaping":         {effect: inventory.FoodStatusEffect{ID: inventory.EffectJumpBoost, DurationTicks: 9600}},
	"minecraft:strong_leaping":       {effect: inventory.FoodStatusEffect{ID: inventory.EffectJumpBoost, DurationTicks: 1800, Amplifier: 1}},
	"minecraft:swiftness":            {effect: inventory.FoodStatusEffect{ID: inventory.EffectSpeed, DurationTicks: 3600}},
	"minecraft:long_swiftness":       {effect: inventory.FoodStatusEffect{ID: inventory.EffectSpeed, DurationTicks: 9600}},
	"minecraft:strong_swiftness":     {effect: inventory.FoodStatusEffect{ID: inventory.EffectSpeed, DurationTicks: 1800, Amplifier: 1}},
	"minecraft:slowness":             {effect: inventory.FoodStatusEffect{ID: inventory.EffectSlowness, DurationTicks: 1800}},
	"minecraft:long_slowness":        {effect: inventory.FoodStatusEffect{ID: inventory.EffectSlowness, DurationTicks: 4800}},
	"minecraft:strong_slowness":      {effect: inventory.FoodStatusEffect{ID: inventory.EffectSlowness, DurationTicks: 400, Amplifier: 3}},
	"minecraft:strength":             {effect: inventory.FoodStatusEffect{ID: inventory.EffectStrength, DurationTicks: 3600}},
	"minecraft:long_strength":        {effect: inventory.FoodStatusEffect{ID: inventory.EffectStrength, DurationTicks: 9600}},
	"minecraft:strong_strength":      {effect: inventory.FoodStatusEffect{ID: inventory.EffectStrength, DurationTicks: 1800, Amplifier: 1}},
	"minecraft:slow_falling":         {effect: inventory.FoodStatusEffect{ID: inventory.EffectSlowFalling, DurationTicks: 1800}},
	"minecraft:long_slow_falling":    {effect: inventory.FoodStatusEffect{ID: inventory.EffectSlowFalling, DurationTicks: 4800}},
	"minecraft:water_breathing":      {effect: inventory.FoodStatusEffect{ID: inventory.EffectWaterBreathing, DurationTicks: 3600}},
	"minecraft:long_water_breathing": {effect: inventory.FoodStatusEffect{ID: inventory.EffectWaterBreathing, DurationTicks: 9600}},
	"minecraft:turtle_master":        {effect: inventory.FoodStatusEffect{ID: inventory.EffectSlowness, DurationTicks: 400, Amplifier: 3}, extraEffect: inventory.FoodStatusEffect{ID: inventory.EffectResistance, DurationTicks: 400, Amplifier: 2}},
	"minecraft:long_turtle_master":   {effect: inventory.FoodStatusEffect{ID: inventory.EffectSlowness, DurationTicks: 800, Amplifier: 3}, extraEffect: inventory.FoodStatusEffect{ID: inventory.EffectResistance, DurationTicks: 800, Amplifier: 2}},
	"minecraft:strong_turtle_master": {effect: inventory.FoodStatusEffect{ID: inventory.EffectSlowness, DurationTicks: 400, Amplifier: 5}, extraEffect: inventory.FoodStatusEffect{ID: inventory.EffectResistance, DurationTicks: 400, Amplifier: 3}},
	"minecraft:invisibility":         {effect: inventory.FoodStatusEffect{ID: inventory.EffectInvisibility, DurationTicks: 3600}},
	"minecraft:long_invisibility":    {effect: inventory.FoodStatusEffect{ID: inventory.EffectInvisibility, DurationTicks: 9600}},
	"minecraft:freezing":             {effect: inventory.FoodStatusEffect{ID: inventory.EffectFreezing, DurationTicks: 900}},
	"minecraft:long_freezing":        {effect: inventory.FoodStatusEffect{ID: inventory.EffectFreezing, DurationTicks: 1800}},
	"minecraft:infested":             {effect: inventory.FoodStatusEffect{ID: inventory.EffectInfested, DurationTicks: 3600}},
	"minecraft:oozing":               {effect: inventory.FoodStatusEffect{ID: inventory.EffectOozing, DurationTicks: 3600}},
	"minecraft:weaving":              {effect: inventory.FoodStatusEffect{ID: inventory.EffectWeaving, DurationTicks: 3600}},
	"minecraft:wind_charged":         {effect: inventory.FoodStatusEffect{ID: inventory.EffectWindCharged, DurationTicks: 3600}},
}

// ConsumePotion drinks a valid potion in a player inventory slot. It does not
// use hunger as a gate. Survival replaces the one-shot bottle with glass; in
// Creative the effect is applied without changing the selected stack.
func (e *Engine) ConsumePotion(playerID int32, slotIndex int) bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive || player.Inventory == nil || slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return false
	}
	stack := &player.Inventory.Slots[slotIndex]
	if stack.ItemID != inventory.ItemWaterPotion || stack.Count != 1 {
		return false
	}
	properties, known := drinkablePotionProperties[inventory.PotionType(*stack)]
	if !known {
		return false
	}
	if properties.instantHeal > 0 {
		player.Health = min(20, player.Health+float32(properties.instantHeal))
	}
	if properties.instantHarm > 0 {
		e.applyPlayerDamageLocked(player, float32(properties.instantHarm), "magic")
	}
	if properties.effect.ID != "" {
		e.addPlayerEffectLocked(player, properties.effect)
	}
	if properties.extraEffect.ID != "" {
		e.addPlayerEffectLocked(player, properties.extraEffect)
	}
	consumedID := stack.ItemID
	if player.GameMode != 1 {
		*stack = inventory.ItemStack{ItemID: inventory.ItemGlassBottle, Count: 1}
	}
	select {
	case e.Events <- WorldEvent{Type: "player_drink", PlayerID: playerID, BlockID: consumedID}:
	default:
	}
	return true
}
