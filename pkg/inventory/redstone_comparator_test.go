package inventory

import "testing"

func TestComparatorBlockStateAndNBTRoundTrip(t *testing.T) {
	for facing := 0; facing < 4; facing++ {
		for _, subtract := range []bool{false, true} {
			for _, powered := range []bool{false, true} {
				state := ComparatorBlockState(facing, subtract, powered, 0)
				gotFacing, gotSubtract, gotPowered, output, ok := ComparatorStateProperties(state)
				if !ok || gotFacing != facing || gotSubtract != subtract || gotPowered != powered || output != 0 {
					t.Fatalf("ComparatorStateProperties(%d)=(%d,%v,%v,%d,%v)", state, gotFacing, gotSubtract, gotPowered, output, ok)
				}
				name, props, ok := BlockStateNBT(state)
				if !ok || name != "minecraft:comparator" {
					t.Fatalf("BlockStateNBT(%d)=(%q,%v,%v)", state, name, props, ok)
				}
				if restored, ok := BlockStateFromNBT(name, props); !ok || restored != state {
					t.Fatalf("BlockStateFromNBT(%q,%v)=(%d,%v), want %d", name, props, restored, ok, state)
				}
			}
		}
	}

	for _, state := range []int32{
		RedstoneComparatorStateBase - 1,
		RedstoneComparatorStateBase + 4*2*2*16,
	} {
		if IsComparatorBlock(state) {
			t.Errorf("IsComparatorBlock(%d)=true for out-of-range state", state)
		}
	}
	if ComparatorBlockState(4, false, false, 0) != 0 || ComparatorBlockState(0, false, false, 16) != 0 {
		t.Error("ComparatorBlockState accepted an invalid facing or output")
	}
}

func TestComparatorCollisionBoxesFollowFacingAndMode(t *testing.T) {
	for facing := 0; facing < 4; facing++ {
		state := ComparatorBlockState(facing, false, false, 0)
		boxes, ok := BlockCollisionBoxes(state)
		if !ok || len(boxes) != 4 {
			t.Fatalf("BlockCollisionBoxes(%d) returned %d boxes, ok=%v; want 4", state, len(boxes), ok)
		}
		if boxes[0] != (BlockBox{MaxX: 1, MaxY: .125, MaxZ: 1}) {
			t.Errorf("facing %d base collision box=%+v", facing, boxes[0])
		}
		front := boxes[3]
		if front.MaxY != .1875 {
			t.Errorf("facing %d compare-mode front marker height=%v, want .1875", facing, front.MaxY)
		}
		wantBounds := [...]BlockBox{
			{MinX: .4375, MinY: .125, MinZ: .1875, MaxX: .5625, MaxY: .1875, MaxZ: .3125},
			{MinX: .6875, MinY: .125, MinZ: .4375, MaxX: .8125, MaxY: .1875, MaxZ: .5625},
			{MinX: .4375, MinY: .125, MinZ: .6875, MaxX: .5625, MaxY: .1875, MaxZ: .8125},
			{MinX: .1875, MinY: .125, MinZ: .4375, MaxX: .3125, MaxY: .1875, MaxZ: .5625},
		}
		if front != wantBounds[facing] {
			t.Errorf("facing %d front marker=%+v, want %+v", facing, front, wantBounds[facing])
		}
	}

	subtractBoxes, ok := ComparatorModelBoxes(ComparatorBlockState(0, true, false, 0))
	if !ok || len(subtractBoxes) != 4 || subtractBoxes[3].MaxY != .3125 {
		t.Errorf("subtract-mode front marker=%+v ok=%v, want height .3125", subtractBoxes, ok)
	}
	if _, ok := ComparatorModelBoxes(RedstoneComparatorStateBase - 1); ok {
		t.Error("ComparatorModelBoxes accepted an invalid state")
	}
}

func TestRepeaterBlockStateAndNBTRoundTrip(t *testing.T) {
	for facing := 0; facing < 4; facing++ {
		for delay := 1; delay <= 4; delay++ {
			for _, locked := range []bool{false, true} {
				for _, powered := range []bool{false, true} {
					state := RepeaterBlockState(facing, delay, locked, powered)
					gotFacing, gotDelay, gotLocked, gotPowered, ok := RepeaterStateProperties(state)
					if !ok || gotFacing != facing || gotDelay != delay || gotLocked != locked || gotPowered != powered {
						t.Fatalf("RepeaterStateProperties(%d)=(%d,%d,%v,%v,%v)", state, gotFacing, gotDelay, gotLocked, gotPowered, ok)
					}
					name, props, ok := BlockStateNBT(state)
					if !ok || name != "minecraft:repeater" {
						t.Fatalf("BlockStateNBT(%d)=(%q,%v,%v)", state, name, props, ok)
					}
					if restored, ok := BlockStateFromNBT(name, props); !ok || restored != state {
						t.Fatalf("BlockStateFromNBT(%q,%v)=(%d,%v), want %d", name, props, restored, ok, state)
					}
				}
			}
		}
	}

	if _, _, _, _, ok := RepeaterStateProperties(RedstoneRepeaterStateBase + 64); ok {
		t.Error("RepeaterStateProperties accepted an out-of-range state")
	}
	if RepeaterBlockState(0, 0, false, false) != 0 || RepeaterBlockState(0, 5, false, false) != 0 {
		t.Error("RepeaterBlockState accepted an invalid facing or delay")
	}
}

func TestRepeaterCollisionBoxesResolveForEveryFacing(t *testing.T) {
	for facing := 0; facing < 4; facing++ {
		state := RepeaterBlockState(facing, 1, false, false)
		boxes, ok := BlockCollisionBoxes(state)
		if !ok || len(boxes) != 3 {
			t.Fatalf("BlockCollisionBoxes(%d) returned %d boxes, ok=%v; want 3", state, len(boxes), ok)
		}
		if boxes[0] != (BlockBox{MaxX: 1, MaxY: .125, MaxZ: 1}) {
			t.Errorf("facing %d base collision box=%+v", facing, boxes[0])
		}
		for i, box := range boxes {
			if box.MinX < 0 || box.MinY < 0 || box.MinZ < 0 || box.MaxX > 1 || box.MaxY > 1 || box.MaxZ > 1 {
				t.Errorf("facing %d box %d lies outside block bounds: %+v", facing, i, box)
			}
		}
	}
	if _, ok := RepeaterModelBoxes(RedstoneRepeaterStateBase - 1); ok {
		t.Error("RepeaterModelBoxes accepted an invalid state")
	}
}
