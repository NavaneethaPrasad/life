package main

import (
	"testing"
)

func TestNewGrid(t *testing.T) {
	grid := NewGrid(6, 0, 0, 1, 0)

	if grid.size != 6 {
		t.Errorf("Expected size 6 but got %d", grid.size)
	}

	if len(grid.data) != 6 {
		t.Errorf("Expected 6 rows but got %d", len(grid.data))
	}

	for i := range grid.data {
		if len(grid.data[i]) != 6 {
			t.Errorf("Expected 6 column in row %d,got %d", i, len(grid.data[i]))
		}
		for j := range grid.data[i] {
			expected := false
			if i == 0 && j == 0 || i == 1 && j == 0 {
				expected = true
			}
			if grid.data[i][j] != expected {
				t.Errorf("Expected cell [%d][%d] to be false got true", i, j)
			}
		}
	}
}

func TestDisplay(t *testing.T) {
	grid := NewGrid(6, 0, 1, 1, 0, 2, 2)
	// grid.data[0][1] = true
	// grid.data[1][0] = true
	// grid.data[2][2] = true
	expected := ".*....\n*.....\n..*...\n......\n......\n......\n"
	result := Display(grid)
	if result != expected {
		t.Error("Expected", expected, "but got", result)
	}
}

func TestCountSingleGrid(t *testing.T) {
	grid := NewGrid(1)
	aliveCount := CountAliveNeighbour(grid, 0, 0)
	expected := uint8(0)
	if aliveCount != expected {
		t.Errorf("Expected %d but got %d!\n", expected, aliveCount)
	}

}
func TestCountAliveNeighbour_TopLeftCorner(t *testing.T) {
	grid := NewGrid(3, 0, 0, 0, 1)

	aliveCount := CountAliveNeighbour(grid, 0, 0)
	expected := uint8(1)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 0, 0, 0, 1, 1, 0)

	aliveCount = CountAliveNeighbour(grid, 0, 0)
	expected = uint8(2)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 0, 0, 0, 1, 1, 0, 1, 1)

	aliveCount = CountAliveNeighbour(grid, 0, 0)
	expected = uint8(3)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}
}

func TestCountAliveNeighbour_TopRightCorner(t *testing.T) {
	grid := NewGrid(3, 0, 2, 0, 1)

	aliveCount := CountAliveNeighbour(grid, 0, 2)
	expected := uint8(1)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 0, 2, 0, 1, 1, 2)

	aliveCount = CountAliveNeighbour(grid, 0, 2)
	expected = uint8(2)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 0, 2, 0, 1, 1, 2, 1, 1)

	aliveCount = CountAliveNeighbour(grid, 0, 2)
	expected = uint8(3)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}
}

func TestCountAliveNeighbour_BottomLeftCorner(t *testing.T) {
	grid := NewGrid(3, 2, 0, 1, 0)

	aliveCount := CountAliveNeighbour(grid, 2, 0)
	expected := uint8(1)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 2, 0, 1, 0, 2, 1)

	aliveCount = CountAliveNeighbour(grid, 2, 0)
	expected = uint8(2)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 2, 0, 1, 0, 2, 1, 1, 1)

	aliveCount = CountAliveNeighbour(grid, 2, 0)
	expected = uint8(3)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}
}

func TestCountAliveNeighbour_BottomRightCorner(t *testing.T) {
	grid := NewGrid(3, 2, 2, 2, 1)

	aliveCount := CountAliveNeighbour(grid, 2, 2)
	expected := uint8(1)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 2, 2, 2, 1, 1, 2)

	aliveCount = CountAliveNeighbour(grid, 2, 2)
	expected = uint8(2)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 2, 2, 2, 1, 1, 2, 1, 1)

	aliveCount = CountAliveNeighbour(grid, 2, 2)
	expected = uint8(3)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}
}

func TestCountAliveNeighbour_TopEdge(t *testing.T) {
	grid := NewGrid(3, 0, 1, 0, 0)
	aliveCount := CountAliveNeighbour(grid, 0, 1)
	expected := uint8(1)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 0, 1, 0, 0, 1, 0)
	aliveCount = CountAliveNeighbour(grid, 0, 1)
	expected = uint8(2)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 0, 1, 0, 0, 1, 0, 1, 1)
	aliveCount = CountAliveNeighbour(grid, 0, 1)
	expected = uint8(3)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 0, 1, 0, 0, 1, 0, 1, 1, 1, 2)
	aliveCount = CountAliveNeighbour(grid, 0, 1)
	expected = uint8(4)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 0, 1, 0, 0, 1, 0, 1, 1, 1, 2, 0, 2)
	aliveCount = CountAliveNeighbour(grid, 0, 1)
	expected = uint8(5)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

}

func TestCountAliveNeighbour_LeftEdge(t *testing.T) {
	grid := NewGrid(3, 1, 0, 2, 0)
	aliveCount := CountAliveNeighbour(grid, 1, 0)
	expected := uint8(1)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 1, 0, 2, 0, 2, 1)
	aliveCount = CountAliveNeighbour(grid, 1, 0)
	expected = uint8(2)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 1, 0, 2, 0, 2, 1, 1, 1)
	aliveCount = CountAliveNeighbour(grid, 1, 0)
	expected = uint8(3)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 1, 0, 2, 0, 2, 1, 1, 1, 0, 1)
	aliveCount = CountAliveNeighbour(grid, 1, 0)
	expected = uint8(4)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 1, 0, 2, 0, 2, 1, 1, 1, 0, 1, 0, 0)
	aliveCount = CountAliveNeighbour(grid, 1, 0)
	expected = uint8(5)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

}

func TestCountAliveNeighbour_BottomEdge(t *testing.T) {
	grid := NewGrid(3, 2, 1, 2, 2)
	aliveCount := CountAliveNeighbour(grid, 2, 1)
	expected := uint8(1)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 2, 1, 2, 2, 1, 2)
	aliveCount = CountAliveNeighbour(grid, 2, 1)
	expected = uint8(2)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 2, 1, 2, 2, 1, 2, 1, 1)
	aliveCount = CountAliveNeighbour(grid, 2, 1)
	expected = uint8(3)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 2, 1, 2, 2, 1, 2, 1, 1, 1, 0)
	aliveCount = CountAliveNeighbour(grid, 2, 1)
	expected = uint8(4)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

	grid = NewGrid(3, 2, 1, 2, 2, 1, 2, 1, 1, 1, 0, 2, 0)
	aliveCount = CountAliveNeighbour(grid, 2, 1)
	expected = uint8(5)

	if aliveCount != expected {
		t.Errorf("Expected %d but got %d", expected, aliveCount)
	}

}

func TestCountAliveNeighbour_RightEdge(t *testing.T) {
	grid := NewGrid(3, 1, 2, 0, 2)
	aliveCount := CountAliveNeighbour(grid, 1, 2)
	expected := uint8(1)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 2, 0, 2, 0, 1)
	aliveCount = CountAliveNeighbour(grid, 1, 2)
	expected = uint8(2)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 2, 0, 2, 0, 1, 1, 1)
	aliveCount = CountAliveNeighbour(grid, 1, 2)
	expected = uint8(3)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 2, 0, 2, 0, 1, 1, 1, 2, 1)
	aliveCount = CountAliveNeighbour(grid, 1, 2)
	expected = uint8(4)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 2, 0, 2, 0, 1, 1, 1, 2, 1, 2, 2)
	aliveCount = CountAliveNeighbour(grid, 1, 2)
	expected = uint8(5)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
}

func TestCountAliveNeighbour_Middle(t *testing.T) {
	grid := NewGrid(3, 1, 1, 1, 0)
	aliveCount := CountAliveNeighbour(grid, 1, 1)
	expected := uint8(1)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 1, 1, 0, 2, 0)
	aliveCount = CountAliveNeighbour(grid, 1, 1)
	expected = uint8(2)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 1, 1, 0, 2, 0, 2, 1)
	aliveCount = CountAliveNeighbour(grid, 1, 1)
	expected = uint8(3)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 1, 1, 0, 2, 0, 2, 1, 2, 2)
	aliveCount = CountAliveNeighbour(grid, 1, 1)
	expected = uint8(4)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 1, 1, 0, 2, 0, 2, 1, 2, 2, 1, 2)
	aliveCount = CountAliveNeighbour(grid, 1, 1)
	expected = uint8(5)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 1, 1, 0, 2, 0, 2, 1, 2, 2, 1, 2, 0, 2)
	aliveCount = CountAliveNeighbour(grid, 1, 1)
	expected = uint8(6)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 1, 1, 0, 2, 0, 2, 1, 2, 2, 1, 2, 0, 2, 0, 1)
	aliveCount = CountAliveNeighbour(grid, 1, 1)
	expected = uint8(7)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
	grid = NewGrid(3, 1, 1, 1, 0, 2, 0, 2, 1, 2, 2, 1, 2, 0, 2, 0, 1, 0, 0)
	aliveCount = CountAliveNeighbour(grid, 1, 1)
	expected = uint8(8)
	if aliveCount != expected {
		t.Errorf("Expected %d alive neighbours, but got %d", expected, aliveCount)
	}
}

func TestRunGeneration_Rule1(t *testing.T) {
	grid := NewGrid(3, 1, 1)
	nextGen := RunGeneration(grid)
	if nextGen.data[1][1] {
		t.Error("Expected cell (1,1) to die due to underpopulation, but it's still alive")
	}
}

func TestRunGeneration_Rule2(t *testing.T) {
	grid := NewGrid(3, 0, 1, 1, 1, 2, 1)
	nextGen := RunGeneration(grid)
	if !nextGen.data[1][1] {
		t.Error("Expected middle cell (1,1) to survive with 2 neighbors, but it died")
	}
}

func TestRunGeneration_Rule3(t *testing.T) {
	grid := NewGrid(3, 1, 1, 1, 0, 0, 1, 1, 2, 0, 2, 2, 1)
	nextGen := RunGeneration(grid)
	if nextGen.data[1][1] {
		t.Error("Expected cell (1,1) to die due to overpopulation, but it's alive")
	}
}

func TestRunGeneration_Rule4(t *testing.T) {
	grid := NewGrid(3, 0, 1, 1, 1, 2, 1)
	nextGen := RunGeneration(grid)
	if !nextGen.data[1][0] {
		t.Error("Expected dead cell (1,0) to become alive due to reproduction, but it stayed dead")
	}
}
