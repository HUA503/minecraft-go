package inventory

const (
	ItemChorusPlant       int32 = 16614
	ItemChorusFlower      int32 = 16615
	ChorusFlowerStateBase int32 = 59100
)

// ChorusFlowerBlockState encodes the vanilla age property (0 through 5).
func ChorusFlowerBlockState(age int) int32 {
	if age < 0 {
		age = 0
	}
	if age > 5 {
		age = 5
	}
	return ChorusFlowerStateBase + int32(age)
}

func ChorusFlowerAge(state int32) (int, bool) {
	age := state - ChorusFlowerStateBase
	return int(age), age >= 0 && age <= 5
}

func IsChorusPlant(state int32) bool { return state == ItemChorusPlant }

func IsChorusBlock(state int32) bool {
	_, flower := ChorusFlowerAge(state)
	return IsChorusPlant(state) || state == ItemChorusFlower || flower
}
