package main

import (
	"battleship/game"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	args := os.Args[1:]

	if len(args) < 1 || len(args) > 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run main.go <input_file_or_folder> [optional_output_file_or_folder]")
		os.Exit(1)
	}

	inputPath := args[0]
	outputProvided := len(args) == 2
	var customOutput string
	if outputProvided {
		customOutput = args[1]
	}

	info, err := os.Stat(inputPath)
	if err != nil {
		fmt.Printf("Invalid input path: %v", err)
	}

	if info.IsDir() {
		// Folder mode
		files, err := os.ReadDir(inputPath)
		if err != nil {
			fmt.Printf("Failed to read input folder: %v", err)
		}

		// Determine output directory
		outputDir := "outputs"
		if outputProvided {
			outputDir = customOutput
		}

		if err := os.MkdirAll(outputDir, 0755); err != nil {
			fmt.Printf("Failed to create output folder: %v", err)
		}

		processed := 0
		for _, file := range files {
			name := file.Name()
			ext := filepath.Ext(name)

			if file.IsDir() || (ext != ".txt" && ext != "") {
				continue // skip non-txt and files with other extensions
			}

			processed++
			fullInputFile := filepath.Join(inputPath, name)
			outputFileName := generateOutputFileName(name)
			fullOutputFile := filepath.Join(outputDir, outputFileName)

			fmt.Printf("Processing %s → %s\n", fullInputFile, fullOutputFile)

			if err := game.ProcessGameFile(fullInputFile, fullOutputFile); err != nil {
				fmt.Printf("Failed to process %s: %v", name, err)
			}
		}

		if processed == 0 {
			fmt.Println(" No valid .txt or extensionless input files found in folder.")
		}
		return
	}

	// Single file mode
	inputFile := filepath.Base(inputPath)
	outputPath := ""

	if outputProvided {
		if stat, err := os.Stat(customOutput); err == nil && stat.IsDir() {
			outputPath = filepath.Join(customOutput, generateOutputFileName(inputFile))
		} else {
			outputPath = customOutput
		}
	} else {
		if err := os.MkdirAll("outputs", 0755); err != nil {
			fmt.Printf("Failed to create outputs folder: %v", err)
		}
		outputPath = filepath.Join("outputs", generateOutputFileName(inputFile))
	}

	if err := game.ProcessGameFile(inputPath, outputPath); err != nil {
		fmt.Printf("Failed to process input file: %v", err)
	}
}

// Helper function to generate output file name
func generateOutputFileName(inputFile string) string {
	ext := filepath.Ext(inputFile) // e.g. ".txt" or ""
	base := strings.TrimSuffix(filepath.Base(inputFile), ext)

	if strings.Contains(base, "inputs") {
		base = strings.Replace(base, "inputs", "output", 1)
	} else if strings.Contains(base, "input") {
		base = strings.Replace(base, "input", "output", 1)
	} else {
		base = base + "_output"
	}

	if ext == "" {
		return base
	}
	return base + ext
}
