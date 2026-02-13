package game

import (
	"math/rand"
	"testing"
)

func TestNewBoardMinimumSize(t *testing.T) {
	b := NewBoard(0, -5)
	if b.Width != 1 || b.Height != 1 {
		t.Fatalf("expected 1x1 board, got %dx%d", b.Width, b.Height)
	}
	if len(b.Cells) != 1 {
		t.Fatalf("expected 1 cell, got %d", len(b.Cells))
	}
}

func TestBoundsAndCellAccess(t *testing.T) {
	b := NewBoard(3, 2)
	if !b.InBounds(0, 0) || !b.InBounds(2, 1) {
		t.Fatal("expected in-bounds positions to be valid")
	}
	if b.InBounds(-1, 0) || b.InBounds(3, 1) {
		t.Fatal("expected out-of-bounds positions to be invalid")
	}

	if b.At(9, 9) != Dead {
		t.Fatal("expected out-of-bounds read to be Dead")
	}

	b.Set(1, 1, Alive)
	if b.At(1, 1) != Alive {
		t.Fatal("expected cell to be set alive")
	}
	b.Set(100, 100, Alive)
	if b.At(100, 100) != Dead {
		t.Fatal("expected out-of-bounds writes to be ignored")
	}
}

func TestStepBlinker(t *testing.T) {
	b := NewBoard(5, 5)
	b.Set(2, 1, Alive)
	b.Set(2, 2, Alive)
	b.Set(2, 3, Alive)

	next := b.Step()
	if next.At(1, 2) != Alive || next.At(2, 2) != Alive || next.At(3, 2) != Alive {
		t.Fatal("expected blinker to rotate to horizontal")
	}
	if next.At(2, 1) != Dead || next.At(2, 3) != Dead {
		t.Fatal("expected vertical endpoints to die")
	}

	next2 := next.Step()
	if next2.At(2, 1) != Alive || next2.At(2, 2) != Alive || next2.At(2, 3) != Alive {
		t.Fatal("expected blinker to rotate back to vertical")
	}
}

func TestStepBlockStillLife(t *testing.T) {
	b := NewBoard(4, 4)
	b.Set(1, 1, Alive)
	b.Set(1, 2, Alive)
	b.Set(2, 1, Alive)
	b.Set(2, 2, Alive)

	next := b.Step()
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if b.At(x, y) != next.At(x, y) {
				t.Fatalf("expected still life at (%d,%d)", x, y)
			}
		}
	}
}

func TestClearAndSeedRandom(t *testing.T) {
	b := NewBoard(6, 6)
	for i := range b.Cells {
		b.Cells[i] = Alive
	}

	b.Clear()
	for i, c := range b.Cells {
		if c != Dead {
			t.Fatalf("expected dead at index %d", i)
		}
	}

	seeded := NewBoard(6, 6)
	rng := rand.New(rand.NewSource(99))
	seeded.SeedRandom(rng, 0.5)

	alive := 0
	for _, c := range seeded.Cells {
		if c == Alive {
			alive++
		}
	}
	if alive == 0 || alive == len(seeded.Cells) {
		t.Fatalf("expected mixed seeded board, got %d alive of %d", alive, len(seeded.Cells))
	}

	seeded.SeedRandom(rand.New(rand.NewSource(1)), 0)
	for _, c := range seeded.Cells {
		if c != Dead {
			t.Fatal("expected all dead with zero probability")
		}
	}

	seeded.SeedRandom(rand.New(rand.NewSource(1)), 1)
	for _, c := range seeded.Cells {
		if c != Alive {
			t.Fatal("expected all alive with probability one")
		}
	}
}
