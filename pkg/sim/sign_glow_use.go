package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// UseSignInk applies glow or removes it using the authoritative held item.
// The inventory and block entity update happen under the same engine lock.
func (e *Engine) UseSignInk(playerID int32, pos world.BlockPos, back, glowing bool) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	dimension := e.GetDimension()
	chunk, err := e.GetChunkInDimensionWithError(dimension, pos.ToChunkPos())
	if err != nil || chunk == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if dimension < 0 || dimension >= len(e.DimensionWorlds) || e.DimensionWorlds[dimension][pos.ToChunkPos()] != chunk || !inventory.IsWoodSignBlock(chunk.GetBlock(pos.X, pos.Y, pos.Z)) {
		return false
	}
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return false
	}
	selectedSlot := player.Inventory.SelectedHotbar
	if selectedSlot < 0 || selectedSlot >= len(player.Inventory.Slots) {
		return false
	}
	selected := &player.Inventory.Slots[selectedSlot]
	itemName := "minecraft:ink_sac"
	if glowing {
		itemName = "minecraft:glow_ink_sac"
	}
	itemID, ok := inventory.ItemIDByRegistryName(itemName)
	if !ok || selected.Count == 0 || selected.ItemID != itemID {
		return false
	}
	entities, err := chunk.BlockEntities()
	if err != nil {
		return false
	}
	sideName := "front_text"
	if back {
		sideName = "back_text"
	}
	found := false
	for _, entity := range entities {
		id, _ := entity.Get("id").(*nbt.StringTag)
		if blockEntityPosition(entity) != pos || id == nil || id.Value != "minecraft:sign" {
			continue
		}
		side, _ := entity.Get(sideName).(*nbt.CompoundTag)
		var current *nbt.ByteTag
		if side != nil {
			current, _ = side.Get("has_glowing_text").(*nbt.ByteTag)
		}
		if (current != nil && current.Value != 0) == glowing {
			return false
		}
		if side == nil {
			messages, _ := signMessages([4]string{})
			side = defaultSignSide(messages)
		}
		value := int8(0)
		if glowing {
			value = 1
		}
		side.Put("has_glowing_text", &nbt.ByteTag{Value: value})
		entity.Put(sideName, side)
		found = true
		break
	}
	if !found {
		entity, makeErr := makeSignBlockEntity(pos, [4]string{})
		if makeErr != nil {
			return false
		}
		side, _ := entity.Get(sideName).(*nbt.CompoundTag)
		value := int8(0)
		if glowing {
			value = 1
		}
		side.Put("has_glowing_text", &nbt.ByteTag{Value: value})
		entities = append(entities, entity)
	}
	if player.GameMode != 1 && player.Inventory.RemoveItem(selectedSlot, 1) != nil {
		return false
	}
	return chunk.SetBlockEntities(entities) == nil
}
