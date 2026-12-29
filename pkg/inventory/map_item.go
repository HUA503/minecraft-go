package inventory

import "github.com/HUA503/minecraft-go/pkg/nbt"

const mapIDComponent = "minecraft:map_id"

// FilledMapID returns the saved map id carried by a map item stack. Empty map
// items and malformed component values have no associated map.
func FilledMapID(stack ItemStack) (int32, bool) {
	if stack.ItemID != ItemMap || stack.Components == nil {
		return 0, false
	}
	id, ok := stack.Components.Get(mapIDComponent).(*nbt.IntTag)
	if !ok || id.Value < 0 {
		return 0, false
	}
	return id.Value, true
}

// SetFilledMapID attaches a valid world map id while preserving the stack's
// other data components. The supplied stack must be a map item.
func SetFilledMapID(stack *ItemStack, id int32) bool {
	if stack == nil || stack.ItemID != ItemMap || id < 0 {
		return false
	}
	if stack.Components == nil {
		stack.Components = nbt.NewCompound()
	} else {
		stack.Components = stack.Clone().Components
	}
	stack.Components.Put(mapIDComponent, &nbt.IntTag{Value: id})
	return true
}

// FilledMapStack creates one map item bound to the supplied persistent map id.
func FilledMapStack(id int32) (ItemStack, bool) {
	stack := ItemStack{ItemID: ItemMap, Count: 1}
	if !SetFilledMapID(&stack, id) {
		return ItemStack{}, false
	}
	return stack, true
}
