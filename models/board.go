package models

import (
	"battleship/constants"
	"fmt"
)

type Board struct {
	Grid  [constants.BoardSize][constants.BoardSize]string
	Ships []*Ship
}

// NewBoard initializes a new empty board
func NewBoard() *Board {
	b := &Board{}
	for i := range b.Grid {
		for j := range b.Grid[i] {
			b.Grid[i][j] = constants.EmptyCell
		}
	}
	return b
}

// InBounds ensures position is inside board boundaries
func (b *Board) InBounds(pos Position) bool {
	return pos.Row >= 0 && pos.Row < constants.BoardSize && pos.Col >= 0 && pos.Col < constants.BoardSize
}

// CanPlaceShip checks if a ship can be placed without overlap and within bounds
func (b *Board) CanPlaceShip(start Position, dir constants.Direction, size int) bool {
	for i := range make([]struct{}, size) {
		r := start.Row
		c := start.Col
		if dir == constants.Down {
			r += i
		} else {
			c += i
		}
		pos := Position{Row: r, Col: c}

		if !b.InBounds(pos) {
			return false
		}

		if b.Grid[r][c] != constants.EmptyCell {
			return false
		}
	}
	return true
}

// PlaceShip actually places a ship on the board grid
func (b *Board) PlaceShip(ship *Ship, start Position, dir constants.Direction) bool {
	if !b.CanPlaceShip(start, dir, ship.Size) {
		return false
	}

	positions := make([]Position, ship.Size)

	for i := range positions {
		r := start.Row
		c := start.Col
		if dir == constants.Down {
			r += i
		} else {
			c += i
		}

		b.Grid[r][c] = ship.Name[:1]
		positions[i] = Position{Row: r, Col: c}
	}

	ship.Positions = positions
	b.Ships = append(b.Ships, ship)
	return true
}

// Fire at a position and return result
func (b *Board) Fire(pos Position) string {
	if !b.InBounds(pos) {
		return "Miss"
	}

	cell := b.Grid[pos.Row][pos.Col]

	if cell == constants.EmptyCell {
		return "Miss"
	}

	for _, ship := range b.Ships {
		if ship.Hit(pos) {
			result := "Hit"
			if ship.IsSunk() {
				result += fmt.Sprintf("\nYou sunk my %s!", ship.Name)
				if b.AllSunk() {
					result += "\nGame Over"
				}
			}
			return result
		}
	}

	return "Miss"
}

// AllSunk checks if all ships are sunk
func (b *Board) AllSunk() bool {
	for _, s := range b.Ships {
		if !s.IsSunk() {
			return false
		}
	}
	return true
}
