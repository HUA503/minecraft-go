package world

import (
	"fmt"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

const maxPlayerItemNBTNodes = maxChunkExtraNBTNodes

// ClonePlayerItemStacks detaches item NBT for an autosave snapshot. The one
// node budget covers every component tree in both slices, including bundle
// contents, so a large player inventory cannot evade the clone limit by
// spreading its NBT across many stacks.
func ClonePlayerItemStacks(inventoryStacks, armorStacks []SavedItemStack) ([]SavedItemStack, []SavedItemStack, error) {
	budget := maxPlayerItemNBTNodes
	cloneStacks := func(label string, source []SavedItemStack) ([]SavedItemStack, error) {
		if source == nil {
			return nil, nil
		}
		cloned := append([]SavedItemStack(nil), source...)
		for stackIndex := range cloned {
			stack := &cloned[stackIndex]
			if stack.Components != nil {
				copied, err := cloneChunkNBTTag(stack.Components, 0, &budget)
				if err != nil {
					return nil, fmt.Errorf("clone %s stack %d components: %w", label, stackIndex, err)
				}
				compound, ok := copied.(*nbt.CompoundTag)
				if !ok {
					return nil, fmt.Errorf("clone %s stack %d components: expected compound, got %T", label, stackIndex, copied)
				}
				stack.Components = compound
			}
			contentCount := int(stack.BundleContentCount)
			if contentCount > len(stack.BundleContents) {
				return nil, fmt.Errorf("clone %s stack %d bundle contents: count %d exceeds capacity %d", label, stackIndex, contentCount, len(stack.BundleContents))
			}
			for contentIndex := 0; contentIndex < contentCount; contentIndex++ {
				content := &stack.BundleContents[contentIndex]
				if content.Components == nil {
					continue
				}
				copied, err := cloneChunkNBTTag(content.Components, 0, &budget)
				if err != nil {
					return nil, fmt.Errorf("clone %s stack %d bundle item %d components: %w", label, stackIndex, contentIndex, err)
				}
				compound, ok := copied.(*nbt.CompoundTag)
				if !ok {
					return nil, fmt.Errorf("clone %s stack %d bundle item %d components: expected compound, got %T", label, stackIndex, contentIndex, copied)
				}
				content.Components = compound
			}
		}
		return cloned, nil
	}

	clonedInventory, err := cloneStacks("inventory", inventoryStacks)
	if err != nil {
		return nil, nil, err
	}
	clonedArmor, err := cloneStacks("armor", armorStacks)
	if err != nil {
		return nil, nil, err
	}
	return clonedInventory, clonedArmor, nil
}
