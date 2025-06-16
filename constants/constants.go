package constants

const BoardSize = 10
const EmptyCell = "_"

type Direction int

const (
	Down Direction = iota
	Right
)

// Direction as string for display
func (d Direction) String() string {
	if d == Down {
		return "down"
	}
	return "right"
}
