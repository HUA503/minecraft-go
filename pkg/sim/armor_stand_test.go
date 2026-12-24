package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestArmorStandPersistsAsStaticEntityAndDropsItsItem(t *testing.T) {
	engine := NewEngine()
	stand := engine.SpawnMob(MobArmorStand, Vec3{X: 4.5, Y: 65, Z: 7.5})
	if stand == nil {
		t.Fatal("failed to spawn armor stand")
	}
	stand.Yaw = 135
	stand.Velocity = Vec3{X: 1, Y: -2, Z: 3}
	stand.TickMob(engine)
	if stand.Position != (Vec3{X: 4.5, Y: 65, Z: 7.5}) || stand.Velocity != (Vec3{}) || stand.IsMoving {
		t.Fatalf("armor stand moved during simulation tick: %+v", stand)
	}

	encoded, err := mobEntityNBT(stand)
	if err != nil {
		t.Fatalf("encode armor stand: %v", err)
	}
	decoded, recognized, err := parseMobEntity(encoded, 0)
	if err != nil || !recognized || decoded == nil {
		t.Fatalf("decode armor stand recognized=%t, err=%v", recognized, err)
	}
	if decoded.Type != MobArmorStand || decoded.Position != stand.Position || decoded.Yaw != stand.Yaw {
		t.Fatalf("decoded armor stand = %+v, want position/yaw preserved", decoded)
	}
	drops := stand.DeathDrops()
	if len(drops) != 1 || drops[0] != (inventory.ItemStack{ItemID: inventory.ItemArmorStand, Count: 1}) {
		t.Fatalf("armor stand death drops = %+v", drops)
	}
}
