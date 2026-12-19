package inventory

import "github.com/HUA503/minecraft-go/pkg/nbt"

// GrindstoneResult computes the output for the Java grindstone's two input
// slots. Inputs are immutable. Experience payout and the vanilla random
// enchantment XP roll are handled by the caller in a future simulation pass.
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
