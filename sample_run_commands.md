# Battleship Game - Sample Run Commands

## Overview
If no output path is provided, the program automatically creates output files in the `outputs/` folder, replacing "input"/"inputs" with "output" in filenames.

## Command Usage Examples

### 1. Process a Single Input File
```bash
go run main.go inputs/basic_inputs
```
- **Input**: Single file `inputs/basic_inputs`
- **Output**: Automatically created in `outputs/basic_output`

### 2. Process All Files in Input Folder
```bash
go run main.go inputs/
```
- **Input**: All valid files in `inputs/` folder
- **Output**: All processed files automatically created in `outputs/` folder

### 3. Process Single File with Custom Output Path
```bash
go run main.go inputs/basic_inputs results/basic_output.txt
```
- **Input**: Single file `inputs/basic_inputs`
- **Output**: Custom file `results/basic_output.txt`
- **Note**: The `results/` folder must exist beforehand (only the file will be created automatically)

### 4. Process Input Folder with Custom Output Folder
```bash
go run main.go inputs/ results/
```
- **Input**: All valid files in `inputs/` folder
- **Output**: All processed files created in `results/` folder
- **Note**: The `results/` folder must exist beforehand (only the files inside will be created automatically)

### 5. Process Root Level File
```bash
go run main.go game_inputs.txt
```
- **Input**: Single file `game_inputs.txt` in the root directory
- **Output**: Automatically created as `outputs/game_output.txt`
- **Use Case**: When you have input files directly in the project root directory

## Important Notes
- **Folder Creation**: Custom output folders must be created manually before running the command
- **File Creation**: Output files are always created automatically
- **File Types**: Only `.txt` files and files without extensions are processed
- **Naming Convention**: 
  - "inputs" → "output" (singular)
  - "input" → "output" (singular)
  - Files without "input" get "_output" suffix
- **Root Files**: Files in the root directory can be processed just like files in subdirectories 