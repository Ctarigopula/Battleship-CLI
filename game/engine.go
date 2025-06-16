package game

import (
	"battleship/models"
	"battleship/utils"
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ProcessGameFile processes game input file and writes output values to file
func ProcessGameFile(inputFile, outputFile string) error {
	inFile, err := os.Open(inputFile)
	if err != nil {
		return err
	}
	defer inFile.Close()

	outFile, err := os.Create(outputFile)
	if err != nil {
		return err
	}
	defer outFile.Close()

	scanner := bufio.NewScanner(inFile)
	board := models.NewBoard()

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		tokens := strings.Fields(line)
		cmd := strings.ToUpper(tokens[0])
		var result string

		switch cmd {
		case "PLACE_SHIP":
			result = handlePlaceShip(board, tokens)
		case "FIRE":
			result = handleFire(board, tokens)
		default:
			result = "Unknown command"
		}

		for _, line := range strings.Split(result, "\n") {
			outFile.WriteString(line + "\n")
		}

		if result == "Game Over" || strings.Contains(result, "Game Over") {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func handlePlaceShip(board *models.Board, tokens []string) string {
	if len(tokens) != 4 {
		return "Invalid PLACE_SHIP command"
	}

	direction := tokens[2]
	dir, err := utils.ParseDirection(direction)
	if err != nil {
		return "Invalid direction"
	}

	position := tokens[3]
	pos, err := utils.ParsePosition(position)
	if err != nil {
		return "Invalid position"
	}

	shipName := tokens[1]
	size := utils.ShipSizeByName(shipName)
	if size == 0 {
		return "Invalid ship name"
	}

	ship := models.NewShip(shipName, size)

	if !board.PlaceShip(ship, pos, dir) {
		return "Cannot place ship there"
	}

	return fmt.Sprintf("Placed %s", shipName)
}

func handleFire(board *models.Board, tokens []string) string {
	if len(tokens) != 2 {
		return "Invalid FIRE command"
	}

	position := tokens[1]
	pos, err := utils.ParsePosition(position)
	if err != nil {
		return "Invalid position"
	}

	return board.Fire(pos)
}
