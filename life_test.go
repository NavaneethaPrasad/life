package main

import (
	"testing"
)

func TestNewGrid(t *testing.T) {
	grid := NewGrid(6)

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
			if grid.data[i][j] {
				t.Errorf("Expected cell [%d][%d] to be false got true", i, j)
			}
		}
	}
}

func TestDisplay(t *testing.T) {
	grid := NewGrid(6)
	grid.data[0][1] = true
	grid.data[1][0] = true
	grid.data[2][2] = true
	expected := ".*....\n*.....\n..*...\n......\n......\n......\n"
	result := Display(grid)
	if result != expected {
		t.Error("Expected", expected, "but got", result)
	}
}
