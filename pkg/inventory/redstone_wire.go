package inventory

import "strconv"

const (
	// The creative item shares its legacy ID with the lit state.
	RedstoneLampOff            int32 = 123
	ItemRedstoneLamp           int32 = 124
	ItemRedstoneDust           int32 = 331
	RedstoneWireStateBase      int32 = 70_000
	RedstoneWireTextureOff     int32 = 71_500
	RedstoneWireTextureOn      int32 = 71_501
	RedstoneWireConnectionNone       = 0
	RedstoneWireConnectionSide       = 1
	RedstoneWireConnectionUp         = 2
)

const (
	RedstoneWireNorth = iota
	RedstoneWireEast
	RedstoneWireSouth
	RedstoneWireWest
)

const redstoneWireShapeCount = 81 // 3 connection states for each of four horizontal directions.

// RedstoneWireBlockState encodes the 0..15 signal strength and four horizontal
// connection shapes. Connections are ordered north, east, south, west and use
// the RedstoneWireConnection constants.
func RedstoneWireBlockState(power int, connections [4]int) int32 {
	if power < 0 || power > 15 {
		return 0
	}
	shape := 0
	multiplier := 1
	for _, connection := range connections {
		if connection < RedstoneWireConnectionNone || connection > RedstoneWireConnectionUp {
			return 0
		}
		shape += connection * multiplier
		multiplier *= 3
	}
	return RedstoneWireStateBase + int32(power*redstoneWireShapeCount+shape)
}

func RedstoneWireStateProperties(state int32) (power int, connections [4]int, ok bool) {
	offset := state - RedstoneWireStateBase
	if offset < 0 || offset >= 16*redstoneWireShapeCount {
		return 0, connections, false
	}
	power = int(offset) / redstoneWireShapeCount
	shape := int(offset) % redstoneWireShapeCount
	for i := range connections {
		connections[i] = shape % 3
		shape /= 3
	}
	return power, connections, true
}

func IsRedstoneWire(state int32) bool {
	if state == ItemRedstoneDust {
		return true
	}
	_, _, ok := RedstoneWireStateProperties(state)
	return ok
}

func RedstoneWireModelBoxes(state int32) ([]BlockBox, bool) {
	_, connections, ok := RedstoneWireStateProperties(state)
	if !ok {
		return nil, false
	}
	const y = float32(1.0 / 16)
	boxes := []BlockBox{{MinX: .375, MinY: 0, MinZ: .375, MaxX: .625, MaxY: y, MaxZ: .625}}
	for direction, connection := range connections {
		if connection == RedstoneWireConnectionNone {
			continue
		}
		box := BlockBox{MinX: .375, MinY: 0, MinZ: .375, MaxX: .625, MaxY: y, MaxZ: .625}
		switch direction {
		case RedstoneWireNorth:
			box.MinZ, box.MaxZ = 0, .375
		case RedstoneWireEast:
			box.MinX, box.MaxX = .625, 1
		case RedstoneWireSouth:
			box.MinZ, box.MaxZ = .625, 1
		case RedstoneWireWest:
			box.MinX, box.MaxX = 0, .375
		}
		boxes = append(boxes, box)
	}
	return boxes, true
}

func RedstoneWireBlockStateNBT(state int32) (map[string]string, bool) {
	power, connections, ok := RedstoneWireStateProperties(state)
	if !ok {
		return nil, false
	}
	values := [...]string{"none", "side", "up"}
	return map[string]string{
		"north": values[connections[RedstoneWireNorth]],
		"east":  values[connections[RedstoneWireEast]],
		"south": values[connections[RedstoneWireSouth]],
		"west":  values[connections[RedstoneWireWest]],
		"power": strconv.Itoa(power),
	}, true
}
