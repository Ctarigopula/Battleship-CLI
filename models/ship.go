package models

type Ship struct {
	Name      string
	Size      int
	Positions []Position
	Hits      map[Position]bool
}

// NewShip creates a new ship
func NewShip(name string, size int) *Ship {
	return &Ship{
		Name: name,
		Size: size,
		Hits: make(map[Position]bool),
	}
}

// IsSunk checks if ship is sunk
func (s *Ship) IsSunk() bool {
	return len(s.Hits) >= s.Size
}

// Hit marks a position as hit if it belongs to this ship
func (s *Ship) Hit(pos Position) bool {
	for _, p := range s.Positions {
		if p == pos {
			s.Hits[pos] = true
			return true
		}
	}
	return false
}
