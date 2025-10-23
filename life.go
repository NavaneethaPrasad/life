package main

import "fmt"

type Grid struct {
	size int
	data [][]bool
}

func NewGrid(size uint8) Grid {
	data := make([][]bool, size) //Create outer slice
	for i := range data {
		data[i] = make([]bool, size) //Create inner slice
	}
	return Grid{
		size: int(size),
		data: data,
	}
}

func Display(g Grid) string {
	result := ""
	for _, row := range g.data {
		for _, cell := range row {
			if cell {
				result += "*"
			} else {
				result += "."
			}
		}
		result += "\n"
	}
	return result
}

func RunGeneration(g Grid) Grid {
	//Loop through all cells
	//Count alive neighbours
	//Apply rules to find next generation
	return g
}

func CountAliveNeighbour(grid, x, y uint8) uint8 {
	return 0
}
func main() {
	grid := NewGrid(6)
	grid.data[0][1] = true
	grid.data[1][0] = true
	grid.data[2][2] = true
	//Set some cell as alive
	fmt.Println(grid.data)

	for {
		nextGeneration := RunGeneration(grid)
		fmt.Println(Display(nextGeneration))
	}
}
