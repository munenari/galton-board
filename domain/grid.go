package domain

import (
	"math"
)

type Grid struct {
	CellSize float64
	Cells    map[int][]EntityId
}

type EntityId uint64 // Compatible with donburi.Entity

func NewGrid(cellSize float64) *Grid {
	return &Grid{
		CellSize: cellSize,
		Cells:    make(map[int][]EntityId),
	}
}

func (g *Grid) hash(x, y float64) int {
	ix := int(math.Floor(x / g.CellSize))
	iy := int(math.Floor(y / g.CellSize))
	return ix*10000 + iy // Simple spatial hashing
}

func (g *Grid) Clear() {
	for k := range g.Cells {
		delete(g.Cells, k)
	}
}

func (g *Grid) Insert(x, y float64, id EntityId) {
	h := g.hash(x, y)
	g.Cells[h] = append(g.Cells[h], id)
}

func (g *Grid) GetNearby(x, y float64) []EntityId {
	var nearby []EntityId
	// Check 3x3 grid around the point
	for dx := -1.0; dx <= 1.0; dx++ {
		for dy := -1.0; dy <= 1.0; dy++ {
			h := g.hash(x+dx*g.CellSize, y+dy*g.CellSize)
			nearby = append(nearby, g.Cells[h]...)
		}
	}
	return nearby
}
