package inventory

import "github.com/HUA503/minecraft-go/pkg/nbt"

type grindstoneEnchantCost struct {
	base, perLevel int64
}

// Values come from the min_cost definitions shipped in Java 26.4.1.
var grindstoneEnchantCosts = map[string]grindstoneEnchantCost{
	"minecraft:aqua_affinity": {1, 0}, "minecraft:bane_of_arthropods": {5, 8},
	"minecraft:binding_curse": {25, 0}, "minecraft:blast_protection": {5, 8},
	"minecraft:breach": {15, 9}, "minecraft:channeling": {25, 0},
	"minecraft:density": {5, 8}, "minecraft:depth_strider": {10, 10},
	"minecraft:efficiency": {1, 10}, "minecraft:feather_falling": {5, 6},
	"minecraft:fire_aspect": {10, 20}, "minecraft:fire_protection": {10, 8},
	"minecraft:flame": {20, 0}, "minecraft:fortune": {15, 9},
	"minecraft:frost_walker": {10, 10}, "minecraft:impaling": {1, 8},
	"minecraft:infinity": {20, 0}, "minecraft:knockback": {5, 20},
	"minecraft:looting": {15, 9}, "minecraft:loyalty": {12, 7},
	"minecraft:luck_of_the_sea": {15, 9}, "minecraft:lunge": {5, 8},
	"minecraft:lure": {15, 9}, "minecraft:mending": {25, 25},
	"minecraft:multishot": {20, 0}, "minecraft:piercing": {1, 10},
	"minecraft:power": {1, 10}, "minecraft:projectile_protection": {3, 6},
	"minecraft:protection": {1, 11}, "minecraft:punch": {12, 20},
	"minecraft:quick_charge": {12, 20}, "minecraft:respiration": {10, 10},
	"minecraft:riptide": {17, 7}, "minecraft:sharpness": {1, 11},
	"minecraft:silk_touch": {15, 0}, "minecraft:smite": {5, 8},
	"minecraft:soul_speed": {10, 10}, "minecraft:sweeping_edge": {5, 9},
	"minecraft:swift_sneak": {25, 25}, "minecraft:thorns": {10, 20},
	"minecraft:unbreaking": {5, 8}, "minecraft:vanishing_curse": {25, 0},
	"minecraft:wind_burst": {15, 9},
}

// GrindstoneResult computes the output for the Java grindstone's two input
// slots. Inputs are immutable; GrindstoneExperience returns the maximum XP
// basis used by vanilla's randomized experience payout.
func GrindstoneResult(first, second ItemStack) (ItemStack, bool) {
	if first.IsEmpty() || first.Count != 1 || (!second.IsEmpty() && second.Count != 1) {
		return ItemStack{}, false
	}
	if second.IsEmpty() {
		out, removed := removeGrindstoneEnchantments(first)
		if removed == 0 && !hasRepairCost(first) {
			return ItemStack{}, false
		}
		clearRepairCost(&out)
		if first.ItemID == ItemEnchantedBook && !hasEnchantments(out, "minecraft:stored_enchantments") {
			out.ItemID = ItemBook
		}
		return out, true
	}
	if first.ItemID != second.ItemID || first.ItemID == ItemEnchantedBook {
		return ItemStack{}, false
	}
	maxDamage := grindstoneMaxDamage(first.ItemID)
	if maxDamage <= 0 {
		return ItemStack{}, false
	}
	remainingFirst := maxDamage - first.Damage
	remainingSecond := maxDamage - second.Damage
	if remainingFirst <= 0 || remainingSecond <= 0 {
		return ItemStack{}, false
	}
	combined := remainingFirst + remainingSecond + maxDamage/20
	if combined > maxDamage {
		combined = maxDamage
	}
	out, _ := removeGrindstoneEnchantments(first)
	out.Damage = maxDamage - combined
	mergeCurseEnchantments(out.Components, second.Components)
	clearRepairCost(&out)
	return out, true
}

// GrindstoneExperience returns the sum of minimum enchantment costs used by
// the vanilla grindstone XP roll. Curses and unknown custom enchantments pay 0.
func GrindstoneExperience(first, second ItemStack) int {
	const maxXP = int64(1<<31 - 1)
	total := int64(0)
	for _, stack := range [...]ItemStack{first, second} {
		for _, component := range []string{"minecraft:enchantments", "minecraft:stored_enchantments"} {
			container, ok := stack.Components.Get(component).(*nbt.CompoundTag)
			if !ok {
				continue
			}
			levels, ok := container.Get("levels").(*nbt.CompoundTag)
			if !ok {
				continue
			}
			for id, levelTag := range levels.Value {
				if isCurseEnchantment(id) {
					continue
				}
				cost, ok := grindstoneEnchantCosts[id]
				if !ok {
					continue
				}
				level, ok := enchantmentLevel(levelTag)
				if !ok || level < 1 {
					continue
				}
				value := cost.base + (level-1)*cost.perLevel
				if value <= 0 {
					continue
				}
				if value > maxXP-total {
					return int(maxXP)
				}
				total += value
			}
		}
	}
	return int(total)
}

// GrindstoneExperienceRange returns the inclusive vanilla XP roll bounds.
func GrindstoneExperienceRange(maxXP int) (minXP, upperXP int) {
	if maxXP <= 0 {
		return 0, 0
	}
	return maxXP/2 + maxXP%2, maxXP
}

func enchantmentLevel(tag nbt.Tag) (int64, bool) {
	switch value := tag.(type) {
	case *nbt.IntTag:
		return int64(value.Value), true
	case *nbt.ShortTag:
		return int64(value.Value), true
	case *nbt.ByteTag:
		return int64(value.Value), true
	default:
		return 0, false
	}
}

func grindstoneMaxDamage(itemID int32) int {
	if props, ok := GetToolProperties(itemID); ok {
		return props.MaxDurability
	}
	switch itemID {
	case ItemElytra:
		return 432
	case ItemShield:
		return 336
	default:
		return 0
	}
}

func removeGrindstoneEnchantments(stack ItemStack) (ItemStack, int) {
	out := stack
	out.Components = cloneComponentRoot(stack.Components)
	removed := 0
	for _, key := range []string{"minecraft:enchantments", "minecraft:stored_enchantments"} {
		container, ok := out.Components.Get(key).(*nbt.CompoundTag)
		if !ok {
			continue
		}
		levels, ok := container.Get("levels").(*nbt.CompoundTag)
		if !ok {
			continue
		}
		kept := nbt.NewCompound()
		for id, level := range levels.Value {
			if isCurseEnchantment(id) {
				kept.Put(id, level)
			} else {
				removed++
			}
		}
		if len(kept.Value) == 0 {
			delete(out.Components.Value, key)
		} else {
			copyContainer := cloneCompound(container)
			copyContainer.Put("levels", kept)
			out.Components.Put(key, copyContainer)
		}
	}
	return out, removed
}

func mergeCurseEnchantments(dst, src *nbt.CompoundTag) {
	if dst == nil || src == nil {
		return
	}
	for _, key := range []string{"minecraft:enchantments", "minecraft:stored_enchantments"} {
		source, ok := src.Get(key).(*nbt.CompoundTag)
		if !ok {
			continue
		}
		sourceLevels, ok := source.Get("levels").(*nbt.CompoundTag)
		if !ok {
			continue
		}
		target := dst.Get(key)
		targetContainer, _ := target.(*nbt.CompoundTag)
		if targetContainer == nil {
			targetContainer = nbt.NewCompound()
		}
		targetLevels, _ := targetContainer.Get("levels").(*nbt.CompoundTag)
		if targetLevels == nil {
			targetLevels = nbt.NewCompound()
		} else {
			targetLevels = cloneCompound(targetLevels)
		}
		for id, level := range sourceLevels.Value {
			if isCurseEnchantment(id) {
				targetLevels.Put(id, level)
			}
		}
		targetContainer = cloneCompound(targetContainer)
		targetContainer.Put("levels", targetLevels)
		dst.Put(key, targetContainer)
	}
}

func hasEnchantments(stack ItemStack, key string) bool {
	container, ok := stack.Components.Get(key).(*nbt.CompoundTag)
	if !ok {
		return false
	}
	levels, ok := container.Get("levels").(*nbt.CompoundTag)
	return ok && len(levels.Value) > 0
}

func isCurseEnchantment(id string) bool {
	return id == "minecraft:binding_curse" || id == "minecraft:vanishing_curse"
}

func hasRepairCost(stack ItemStack) bool {
	return stack.Components != nil && stack.Components.GetInt("minecraft:repair_cost") > 0
}

func clearRepairCost(stack *ItemStack) {
	if stack == nil || stack.Components == nil {
		return
	}
	delete(stack.Components.Value, "minecraft:repair_cost")
	if len(stack.Components.Value) == 0 {
		stack.Components = nil
	}
}

func cloneComponentRoot(root *nbt.CompoundTag) *nbt.CompoundTag {
	if root == nil {
		return nbt.NewCompound()
	}
	return cloneCompound(root)
}

func cloneCompound(src *nbt.CompoundTag) *nbt.CompoundTag {
	copy := nbt.NewCompound()
	if src != nil {
		for key, value := range src.Value {
			copy.Put(key, cloneTag(value))
		}
	}
	return copy
}

func cloneTag(tag nbt.Tag) nbt.Tag {
	switch value := tag.(type) {
	case *nbt.CompoundTag:
		return cloneCompound(value)
	case *nbt.ListTag:
		copy := &nbt.ListTag{ElementType: value.ElementType, Elements: make([]nbt.Tag, len(value.Elements))}
		for i, entry := range value.Elements {
			copy.Elements[i] = cloneTag(entry)
		}
		return copy
	case *nbt.ByteArrayTag:
		return &nbt.ByteArrayTag{Value: append([]byte(nil), value.Value...)}
	case *nbt.IntArrayTag:
		return &nbt.IntArrayTag{Value: append([]int32(nil), value.Value...)}
	case *nbt.LongArrayTag:
		return &nbt.LongArrayTag{Value: append([]int64(nil), value.Value...)}
	case *nbt.ByteTag:
		return &nbt.ByteTag{Value: value.Value}
	case *nbt.ShortTag:
		return &nbt.ShortTag{Value: value.Value}
	case *nbt.IntTag:
		return &nbt.IntTag{Value: value.Value}
	case *nbt.LongTag:
		return &nbt.LongTag{Value: value.Value}
	case *nbt.FloatTag:
		return &nbt.FloatTag{Value: value.Value}
	case *nbt.DoubleTag:
		return &nbt.DoubleTag{Value: value.Value}
	case *nbt.StringTag:
		return &nbt.StringTag{Value: value.Value}
	default:
		return tag
	}
}
