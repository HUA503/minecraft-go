package inventory

import "testing"

func TestCaveVinesStatesAndNBT(t *testing.T) {
	for _, head := range []bool{false, true} {
		for _, berries := range []bool{false, true} {
			state := CaveVinesState(head, berries)
			gotHead, gotBerries, ok := CaveVinesStateProperties(state)
			if !ok || gotHead != head || gotBerries != berries || !IsClimbableBlock(state) || BlockItemForState(state) != ItemGlowBerries {
				t.Fatalf("state %d decoded as head=%v berries=%v ok=%v", state, gotHead, gotBerries, ok)
			}
			name, props, ok := BlockStateNBT(state)
			wantName := "minecraft:cave_vines_plant"
			if head {
				wantName = "minecraft:cave_vines"
			}
			if !ok || name != wantName || props["berries"] != map[bool]string{true: "true", false: "false"}[berries] {
				t.Fatalf("state %d encoded as %s %v, ok=%v", state, name, props, ok)
			}
			if restored, ok := BlockStateFromNBT(name, props); !ok || restored != state {
				t.Fatalf("NBT round trip = %d, %v; want %d", restored, ok, state)
			}
		}
	}
	if _, _, ok := CaveVinesStateProperties(CaveVinesStateBase - 1); ok {
		t.Fatal("accepted a state below cave vines range")
	}
}
