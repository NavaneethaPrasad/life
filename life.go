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
	return "hello"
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
	//Set some cell as alive
	fmt.Println(grid.data)
	for {
		nextGeneration := RunGeneration(grid)
		fmt.Println(Display(nextGeneration))
	}
}
