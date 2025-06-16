package utils

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"battleship/constants"
	"battleship/models"
)

// ParsePosition converts user input like "A1" to Position struct
func ParsePosition(pos string) (models.Position, error) {
	if len(pos) < 2 || len(pos) > 3 {
		return models.Position{}, fmt.Errorf("invalid position format")
	}
	rowChar := unicode.ToUpper(rune(pos[0]))
	if rowChar < 'A' || rowChar > 'J' {
		return models.Position{}, fmt.Errorf("invalid row character")
	}
	row := int(rowChar - 'A')
	colStr := pos[1:]
	col, err := strconv.Atoi(colStr)
	if err != nil || col < 1 || col > 10 {
		return models.Position{}, fmt.Errorf("invalid column")
	}
	return models.Position{Row: row, Col: col - 1}, nil
}

// ParseDirection parses direction from string to enum
func ParseDirection(dir string) (constants.Direction, error) {
	switch strings.ToLower(dir) {
	case "down":
		return constants.Down, nil
	case "right":
		return constants.Right, nil
	}
	return constants.Right, fmt.Errorf("invalid direction")
}

// ShipSizeByName looks up ship size by name
func ShipSizeByName(name string) int {
	switch strings.ToLower(name) {
	case "carrier":
		return 5
	case "battleship":
		return 4
	case "cruiser":
		return 3
	case "submarine":
		return 3
	case "destroyer":
		return 2
	}
	return 0
}
