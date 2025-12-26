package game

import "math/rand"

type CellState uint8

const (
	Dead CellState = iota
	Alive
)

type Board struct {
	Width  int
	Height int
	Cells  []CellState
}

func NewBoard(width, height int) Board {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return Board{
		Width:  width,
		Height: height,
		Cells:  make([]CellState, width*height),
	}
}

func (b Board) Index(x, y int) int {
	return y*b.Width + x
}

func (b Board) InBounds(x, y int) bool {
	return x >= 0 && x < b.Width && y >= 0 && y < b.Height
}

func (b Board) At(x, y int) CellState {
	if !b.InBounds(x, y) {
		return Dead
	}
	return b.Cells[b.Index(x, y)]
}

func (b Board) Set(x, y int, state CellState) {
	if !b.InBounds(x, y) {
		return
	}
	b.Cells[b.Index(x, y)] = state
}

func (b Board) Clear() {
	for i := range b.Cells {
		b.Cells[i] = Dead
	}
}

func (b Board) SeedRandom(rng *rand.Rand, aliveProbability float64) {
	if rng == nil {
		rng = rand.New(rand.NewSource(rand.Int63()))
	}
	if aliveProbability <= 0 {
		b.Clear()
		return
	}
	if aliveProbability >= 1 {
		for i := range b.Cells {
			b.Cells[i] = Alive
		}
		return
	}
	for i := range b.Cells {
		if rng.Float64() < aliveProbability {
			b.Cells[i] = Alive
		} else {
			b.Cells[i] = Dead
		}
	}
}

func (b Board) Step() Board {
	next := NewBoard(b.Width, b.Height)
	for y := 0; y < b.Height; y++ {
		for x := 0; x < b.Width; x++ {
			aliveNeighbors := 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx == 0 && dy == 0 {
						continue
					}
					if b.At(x+dx, y+dy) == Alive {
						aliveNeighbors++
					}
				}
			}
			cell := b.At(x, y)
			if cell == Alive {
				if aliveNeighbors == 2 || aliveNeighbors == 3 {
					next.Set(x, y, Alive)
				}
			} else {
				if aliveNeighbors == 3 {
					next.Set(x, y, Alive)
				}
			}
		}
	}
	return next
}
