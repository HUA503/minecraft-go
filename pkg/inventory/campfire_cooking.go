package inventory

const CampfireCookTime = 600 // Vanilla campfires cook one item in 30 seconds.

type CampfireCookingSlot struct {
	Input    ItemStack
	Progress int
}

// CampfireBlockEntity keeps the four food slots and their independent cook timers.
type CampfireBlockEntity struct {
	Slots [4]CampfireCookingSlot
}

func IsCampfireFood(itemID int32) bool {
	recipe, ok := MatchSmelting(itemID)
	if !ok {
		return false
	}
	switch recipe.OutputID {
	case ItemCookedPorkchop, ItemSteak, ItemCookedChicken, ItemCookedMutton, ItemCookedRabbit, ItemCookedCod, ItemCookedSalmon, ItemBakedPotato:
		return true
	default:
		return false
	}
}

// InsertOne takes one valid campfire food and returns its slot index.
func (c *CampfireBlockEntity) InsertOne(stack ItemStack) (int, bool) {
	if c == nil || stack.IsEmpty() || stack.Count <= 0 || !IsCampfireFood(stack.ItemID) {
		return -1, false
	}
	for i := range c.Slots {
		if c.Slots[i].Input.IsEmpty() {
			c.Slots[i] = CampfireCookingSlot{Input: ItemStack{ItemID: stack.ItemID, Count: 1, Damage: stack.Damage}}
			return i, true
		}
	}
	return -1, false
}

// Tick advances each occupied slot independently and returns cooked output stacks.
func (c *CampfireBlockEntity) Tick(lit bool) []ItemStack {
	if c == nil || !lit {
		return nil
	}
	var cooked []ItemStack
	for i := range c.Slots {
		slot := &c.Slots[i]
		if slot.Input.IsEmpty() {
			continue
		}
		recipe, ok := MatchSmelting(slot.Input.ItemID)
		if !ok || !IsCampfireFood(slot.Input.ItemID) {
			continue
		}
		slot.Progress++
		if slot.Progress < CampfireCookTime {
			continue
		}
		cooked = append(cooked, ItemStack{ItemID: recipe.OutputID, Count: 1})
		*slot = CampfireCookingSlot{}
	}
	return cooked
}
