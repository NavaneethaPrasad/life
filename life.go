package main

import "fmt"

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
	//Loop through all cells
	//Count alive neighbours
	//Apply rules to find next generation
	return g
}

func CountAliveNeighbour(grid Grid, x, y uint8) uint8 {
	count := 0
	s := uint8(grid.size) - 1
	//TopLeftCorner
	if x == 0 && y == 0 {
		count += b2i(grid.data[x][y+1])
		count += b2i(grid.data[x+1][y])
		count += b2i(grid.data[x+1][y+1])
	}

	//TopRightCorner
	if x == 0 && y == s {
		count += b2i(grid.data[x][y-1])
		count += b2i(grid.data[x+1][y])
		count += b2i(grid.data[x+1][y-1])
	}

	//BottomLeftCorner
	if x == s && y == 0 {
		count += b2i(grid.data[x-1][y])
		count += b2i(grid.data[x][y+1])
		count += b2i(grid.data[x-1][y+1])
	}

	//BottomRightCorner
	if x == s && y == s {
		count += b2i(grid.data[x][y-1])
		count += b2i(grid.data[x-1][y])
		count += b2i(grid.data[x-1][y-1])
	}

	//Top Edge
	if x == 0 && y > 0 && y < s {
		count += b2i(grid.data[x][y-1])
		count += b2i(grid.data[x+1][y-1])
		count += b2i(grid.data[x+1][y])
		count += b2i(grid.data[x+1][y+1])
		count += b2i(grid.data[x][y+1])
	}

	//Left Edge
	if y == 0 && x > 0 && x < s {
		count += b2i(grid.data[x+1][y])
		count += b2i(grid.data[x+1][y+1])
		count += b2i(grid.data[x][y+1])
		count += b2i(grid.data[x-1][y+1])
		count += b2i(grid.data[x-1][y])
	}

	//Bottom Edge
	if x == s && y > 0 && y < s {
		count += b2i(grid.data[x][y+1])
		count += b2i(grid.data[x-1][y+1])
		count += b2i(grid.data[x-1][y])
		count += b2i(grid.data[x-1][y-1])
		count += b2i(grid.data[x][y-1])
	}

	//Right Edge
	if y == s && x > 0 && x < s {
		count += b2i(grid.data[x-1][y])
		count += b2i(grid.data[x-1][y-1])
		count += b2i(grid.data[x][y-1])
		count += b2i(grid.data[x+1][y-1])
		count += b2i(grid.data[x+1][y])
		return uint8(count)
	}
	//Middle
	if x > 0 && x < s && y > 0 && y < s {
		count += b2i(grid.data[x][y-1])
		count += b2i(grid.data[x+1][y-1])
		count += b2i(grid.data[x+1][y])
		count += b2i(grid.data[x+1][y+1])
		count += b2i(grid.data[x][y+1])
		count += b2i(grid.data[x-1][y+1])
		count += b2i(grid.data[x-1][y])
		count += b2i(grid.data[x-1][y-1])
	}

	return uint8(count)
}
func main() {
	grid := NewGrid(6, 0, 1, 1, 0, 2, 2)
	// grid.data[0][1] = true
	// grid.data[1][0] = true
	// grid.data[2][2] = true
	// //Set some cell as alive
	fmt.Println(grid.data)
	fmt.Println(CountAliveNeighbour(grid, 0, 0))
	// for {
	nextGeneration := RunGeneration(grid)
	fmt.Println(Display(nextGeneration))
	// }
}
