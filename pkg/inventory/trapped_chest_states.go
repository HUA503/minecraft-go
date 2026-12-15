package inventory

const (
	TrappedChestStateBase  int32 = 55300
	TrappedChestTypeSingle       = 0
	TrappedChestTypeLeft         = 1
	TrappedChestTypeRight        = 2
)

// TrappedChestBlockState encodes the facing, double-chest half, and
// waterlogged property. ItemTrappedChest is the north-facing single default.
func TrappedChestBlockState(facing, chestType int, waterlogged bool) int32 {
	if facing < 0 || facing > 3 || chestType < TrappedChestTypeSingle || chestType > TrappedChestTypeRight {
		return 0
	}
	if facing == 0 && chestType == TrappedChestTypeSingle && !waterlogged {
		return ItemTrappedChest
	}
	waterBit := 0
	if waterlogged {
		waterBit = 1
	}
	return TrappedChestStateBase + int32(facing*6+chestType*2+waterBit)
}

// TrappedChestStateProperties returns the serialized chest properties.
func TrappedChestStateProperties(state int32) (facing, chestType int, waterlogged bool, ok bool) {
	if state == ItemTrappedChest {
		return 0, TrappedChestTypeSingle, false, true
	}
	index := state - TrappedChestStateBase
	if index < 0 || index >= 24 {
		return 0, 0, false, false
	}
	return int(index / 6), int(index%6) / 2, index%2 != 0, true
}
