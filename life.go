package main

import (
	"fmt"
	"time"
)

type Grid struct {
	size int
	data [][]bool
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func NewGrid(size uint8, live ...int) Grid {
	grid := make([][]bool, size) //Create outer slice
	for i := range grid {
		grid[i] = make([]bool, size) //Create inner slice
	}
	for i := 0; i < len(live); i = i + 2 {
		x := live[i]
		y := live[i+1]
		grid[x][y] = true
	}
	return Grid{
		size: int(size),
		data: grid,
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
	ret := NewGrid(uint8(g.size))
	for i := 0; i < g.size; i++ {
		for j := 0; j < g.size; j++ {
			aliveNeighbour := CountAliveNeighbour(g, uint8(i), uint8(j))
			cell := g.data[i][j]
			if cell {
				// Rule 1 & 3: Underpopulation or Overpopulation
				if aliveNeighbour < 2 || aliveNeighbour > 3 {
					ret.data[i][j] = false
					// Rule 2: Lives on to the next generation
				} else if aliveNeighbour == 2 || aliveNeighbour == 3 {
					ret.data[i][j] = true
				}
			} else {
				// Rule 4: Reproduction
				if aliveNeighbour == 3 {
					ret.data[i][j] = true
				} else {
					ret.data[i][j] = false
				}
			}
		}
	}
	return ret
}

func CountAliveNeighbour(grid Grid, x, y uint8) uint8 {
	s := uint8(grid.size) - 1
	if grid.size == 1 {
		return (0)
	}
	//TopLeftCorner
	if x == 0 && y == 0 {
		return uint8(b2i(grid.data[x][y+1]) +
			b2i(grid.data[x+1][y]) +
			b2i(grid.data[x+1][y+1]))
	}

	//TopRightCorner
	if x == 0 && y == s {
		return uint8(b2i(grid.data[x][y-1]) +
			b2i(grid.data[x+1][y]) +
			b2i(grid.data[x+1][y-1]))
	}

	//BottomLeftCorner
	if x == s && y == 0 {
		return uint8(b2i(grid.data[x-1][y]) +
			b2i(grid.data[x][y+1]) +
			b2i(grid.data[x-1][y+1]))
	}

	//BottomRightCorner
	if x == s && y == s {
		return uint8(b2i(grid.data[x][y-1]) +
			b2i(grid.data[x-1][y]) +
			b2i(grid.data[x-1][y-1]))
	}

	//Top Edge
	if x == 0 {
		return uint8(b2i(grid.data[x][y-1]) +
			b2i(grid.data[x+1][y-1]) +
			b2i(grid.data[x+1][y]) +
			b2i(grid.data[x+1][y+1]) +
			b2i(grid.data[x][y+1]))
	}

	//Left Edge
	if y == 0 {
		return uint8(b2i(grid.data[x+1][y]) +
			b2i(grid.data[x+1][y+1]) +
			b2i(grid.data[x][y+1]) +
			b2i(grid.data[x-1][y+1]) +
			b2i(grid.data[x-1][y]))
	}

	//Bottom Edge
	if x == s {
		return uint8(b2i(grid.data[x][y+1]) +
			b2i(grid.data[x-1][y+1]) +
			b2i(grid.data[x-1][y]) +
			b2i(grid.data[x-1][y-1]) +
			b2i(grid.data[x][y-1]))
	}

	//Right Edge
	if y == s && x > 0 && x < s {
		return uint8(b2i(grid.data[x-1][y]) +
			b2i(grid.data[x-1][y-1]) +
			b2i(grid.data[x][y-1]) +
			b2i(grid.data[x+1][y-1]) +
			b2i(grid.data[x+1][y]))
	}
	//Middle
	return uint8(b2i(grid.data[x][y-1]) +
		b2i(grid.data[x+1][y-1]) +
		b2i(grid.data[x+1][y]) +
		b2i(grid.data[x+1][y+1]) +
		b2i(grid.data[x][y+1]) +
		b2i(grid.data[x-1][y+1]) +
		b2i(grid.data[x-1][y]) +
		b2i(grid.data[x-1][y-1]))
}
func main() {
	grid := NewGrid(20, 1, 2, 2, 3, 3, 1, 3, 2, 3, 3)

	fmt.Print(Display(grid))

	for {
		fmt.Print("\033[H\033[2J\033[3J") //clear screen
		fmt.Print(Display(grid))
		time.Sleep(1 * time.Second)
		grid = RunGeneration(grid)
	}
}
