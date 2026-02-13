//go:build js && wasm

package main

import (
	"math/rand"
	"sync"
	"syscall/js"
	"time"

	"github.com/SwastikGorai/game-of-life/internal/game"
)

type engine struct {
	mu    sync.Mutex
	board game.Board
	rng   *rand.Rand
}

func newEngine() *engine {
	return &engine{
		board: game.NewBoard(128, 72),
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (e *engine) setBoard(width, height int) {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	e.board = game.NewBoard(width, height)
}

func (e *engine) resize(width, height int, center bool) {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	next := game.NewBoard(width, height)
	if center {
		offsetX := (width - e.board.Width) / 2
		offsetY := (height - e.board.Height) / 2
		for y := 0; y < e.board.Height; y++ {
			for x := 0; x < e.board.Width; x++ {
				tx := x + offsetX
				ty := y + offsetY
				if next.InBounds(tx, ty) {
					next.Set(tx, ty, e.board.At(x, y))
				}
			}
		}
	} else {
		minW := e.board.Width
		if width < minW {
			minW = width
		}
		minH := e.board.Height
		if height < minH {
			minH = height
		}
		for y := 0; y < minH; y++ {
			for x := 0; x < minW; x++ {
				next.Set(x, y, e.board.At(x, y))
			}
		}
	}
	e.board = next
}

func toInt(args []js.Value, idx int, fallback int) int {
	if idx >= len(args) {
		return fallback
	}
	if args[idx].Type() != js.TypeNumber {
		return fallback
	}
	return args[idx].Int()
}

func toFloat(args []js.Value, idx int, fallback float64) float64 {
	if idx >= len(args) {
		return fallback
	}
	if args[idx].Type() != js.TypeNumber {
		return fallback
	}
	return args[idx].Float()
}

func toBool(args []js.Value, idx int, fallback bool) bool {
	if idx >= len(args) {
		return fallback
	}
	if args[idx].Type() != js.TypeBoolean {
		return fallback
	}
	return args[idx].Bool()
}

func (e *engine) cellsAsBytes() []byte {
	cells := make([]byte, len(e.board.Cells))
	for i, state := range e.board.Cells {
		if state == game.Alive {
			cells[i] = 1
		}
	}
	return cells
}

func main() {
	eng := newEngine()

	gol := map[string]any{
		"init": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			eng.setBoard(toInt(args, 0, eng.board.Width), toInt(args, 1, eng.board.Height))
			return nil
		}),
		"step": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			eng.board = eng.board.Step()
			return nil
		}),
		"setCell": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			x := toInt(args, 0, -1)
			y := toInt(args, 1, -1)
			alive := toBool(args, 2, false)
			if alive {
				eng.board.Set(x, y, game.Alive)
			} else {
				eng.board.Set(x, y, game.Dead)
			}
			return nil
		}),
		"toggleCell": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			x := toInt(args, 0, -1)
			y := toInt(args, 1, -1)
			if eng.board.At(x, y) == game.Alive {
				eng.board.Set(x, y, game.Dead)
			} else {
				eng.board.Set(x, y, game.Alive)
			}
			return nil
		}),
		"clear": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			eng.board.Clear()
			return nil
		}),
		"seed": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			probability := toFloat(args, 0, 0.33)
			seed := toInt(args, 1, 0)
			if seed != 0 {
				eng.rng = rand.New(rand.NewSource(int64(seed)))
			}
			eng.board.SeedRandom(eng.rng, probability)
			return nil
		}),
		"resize": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			width := toInt(args, 0, eng.board.Width)
			height := toInt(args, 1, eng.board.Height)
			center := toBool(args, 2, false)
			eng.resize(width, height, center)
			return nil
		}),
		"getCells": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			cells := eng.cellsAsBytes()
			eng.mu.Unlock()
			arr := js.Global().Get("Uint8Array").New(len(cells))
			js.CopyBytesToJS(arr, cells)
			return arr
		}),
		"getWidth": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			return eng.board.Width
		}),
		"getHeight": js.FuncOf(func(this js.Value, args []js.Value) any {
			eng.mu.Lock()
			defer eng.mu.Unlock()
			return eng.board.Height
		}),
	}

	js.Global().Set("GOL", js.ValueOf(gol))
	select {}
}
