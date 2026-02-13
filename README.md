<div align="center">


  # 🎮 Game of Life

  ### A Beautiful Terminal-Based Cellular Automaton

  [![Go Version](https://img.shields.io/badge/Go-1.25.5-00ADD8?style=for-the-badge&logo=go)](https://go.dev/)
  [![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)
  [![Bubble Tea](https://img.shields.io/badge/Bubble_Tea-1.3.10-5A56E9?style=for-the-badge)](https://github.com/charmbracelet/bubbletea)

  [Features](#-features) • [Demo](#-demo) • [Installation](#-installation) • [Web Build](#-web-build) • [Controls](#-controls) • [Color Schemes](#-color-schemes)

</div>

---

## [📖] About

This **Game Of Life** is a **terminal-based** implementation of Conway's famous cellular automaton, built with [Go](https://go.dev/) and the [Charm Bubble Tea](https://github.com/charmbracelet/bubbletea) framework.


### What is Conway's Game of Life?

The Game of Life is a zero-player game devised by mathematician John Conway in 1970. Its evolution is determined by its initial state, requiring no further input (you can, however, add your input in this variant). The game consists of a grid of cells that can be in one of two states: *alive* or *dead*. Each cell interacts with its eight neighbors, following these simple rules:

1. **Underpopulation**: A live cell with fewer than two live neighbors dies
2. **Survival**: A live cell with two or three live neighbors lives on
3. **Overpopulation**: A live cell with more than three live neighbors dies
4. **Reproduction**: A dead cell with exactly three live neighbors becomes a live cell


---

## [✨] Features

###  *Multiple Color Schemes*
- **Neon** - Vibrant arcade colors with laser grid effects
- **Amber CRT** - Retro terminal warmth, like that of vintage monitors
- **Ice** - Cool, crisp colors with clean edges
- **Mono** - Minimalist design with high contrast

###  *Interactive Controls*
- Full keyboard and mouse support
- Real-time speed adjustment
- Play/pause simulation
- Single-step mode for detailed observation
- Random seed generation
- Manual cell editing

### *Good UX*
- Dynamic board resizing (auto-adjusts to terminal size)
- Visual feedback for cell states
- Responsive cursor highlighting
- Good animations
- Setup via terminal for configuration

---

## [🎬] Demo

### Overview


![Main Demo](assets/gifs/sample.gif)

> * The Game Of Life with the Neon color scheme*

### Color Schemes in Action


| Neon 🌟 | Amber CRT 📟 |
|:------:|:-----------:|
| ![Neon Scheme](assets/screenshots/neon.png) | ![Amber Scheme](assets/screenshots/amber.png) |

| Ice ❄️ | Mono ⚫ |
|:------:|:------:|
| ![Ice Scheme](assets/screenshots/ice.png) | ![Mono Scheme](assets/screenshots/mono.png) |

---

## [🚀] Installation

### Prerequisites

- **Go** 1.25.5 or higher ([Install Go](https://go.dev/dl/))
- A terminal that supports ANSI colors (most modern terminals)


### Run Directly with Go

```bash
# clone the repository
git clone https://github.com/SwastikGorai/game-of-life.git
cd game-of-life

# Run directly
go run ./cmd/game-of-life
```

---

## [🌐] Web Build

This repo now includes a browser/WebGPU app in `web/` that reuses the Go simulation via WASM.

### Build + Run (Web)

```bash
# install web dependencies
npm --prefix web install

# build wasm + run vite dev server
make web-dev
```

### Production Build

```bash
make web-build
```

Static output is generated in `web/dist`.

### Web docs

- `docs/webgpu-todo.md` - implementation checklist
- `docs/webgpu-explanation.md` - architecture notes
- `docs/web-deploy.md` - deploy steps (Vercel/Netlify/Cloudflare Pages)

---

## [🎮] Controls

### Main Controls

| Key | Action |
|:---:|--------|
| `p` | Toggle play/pause |
| `s` | Single step (advance one generation) |
| `r` | Random seed the board |
| `c` | Clear all cells |
| `q` / `Ctrl+C` | Quit application |

### Movement & Editing

| Key | Action |
|:---:|--------|
| `Arrow Keys` or `hjkl` | Move cursor |
| `Space` or `Left Click` | Toggle cell (alive/dead) |
| `Right Click` | Alternative toggle |

### Speed Control

| Key | Action |
|:---:|--------|
| `+` / `=` | Increase simulation speed |
| `-` / `_` | Decrease simulation speed |

### Setup Screen

| Key | Action |
|:---:|--------|
| `Tab` | Switch between color schemes |
| `Enter` | Select and start game |
| `q` / `Ctrl+C` | Quit |

---

## 🎨 Color Schemes

### Neon 🌟
> The Neon scheme features bright, glowing colors that pop against a dark background, creating a catchy visual experience

**Best for**: Late-night coding sessions, demo presentations

### Amber CRT 📟
> The warm amber tones recreate the iconic look of vintage terminal monitors with that classic phosphor glow

**Best for**: Retro computing enthusiasts, vintage terminal fans

### Ice ❄️
> Cool and refreshing the Ice scheme brings crisp, clean colors to the terminal

**Best for**: Daytime use, clean aesthetics, modern feel

### Mono ⚫
> The Mono scheme strips away the colors, leaving pure, high-contrast visuals

**Best for**: Accessibility, minimal distractions, classic terminal feel

---

## [🏗️] Project Structure

```
game-of-life/
├── cmd/
│   └── game-of-life/         # appplication entry point
│       └── main.go
│   └── game-of-life-wasm/    # wasm entrypoint for browser API
│       └── main.go
├── internal/
│   ├── game/                 # Core game logic
│   │   └── state.go          # Board,cell states, rules
│   └── tui/                  # Terminal User Interface
│       ├── model.go          # Main Bubble Tea model
│       ├── setup.go          # Setup screen
│       └── colors.go         # Color scheme definitions
├── web/                      # TypeScript + Vite + WebGPU frontend
│   ├── public/               # wasm_exec.js + game_of_life.wasm
│   └── src/                  # app + renderer + tests
├── docs/                     # architecture + TODO + deploy docs
├── assets/                   # Media assets
│   ├── screenshots/          
│   └── gifs/                 
├── Makefile                  # wasm/web helper targets
├── go.mod                    # Go module definition
├── go.sum                    # Dependency checksums
└── README.md                 # This file
```

---

## [🛠️] Technical Details

### Tech Stack

- **Language**: Go 1.25.5
- **UI Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea) v1.3.10
- **Styling**: [Lipgloss](https://github.com/charmbracelet/lipgloss) v1.1.0
- **Components**: [Bubbles](https://github.com/charmbracelet/bubbles) v0.18.0




---


## [🙏] Acknowledgments

- **John Conway** - For creating the Game of Life
- **Charm Team** - For the amazing Bubble Tea framework and ecosystem
- **Go Community** - For the excellent language and tooling

---

## [📚] Resources

- [Conway's Game of Life - Wikipedia](https://en.wikipedia.org/wiki/Conway%27s_Game_of_Life)
- [Bubble Tea Documentation](https://github.com/charmbracelet/bubbletea)
- [Lipgloss Styling Guide](https://github.com/charmbracelet/lipgloss)
- [Go Programming Language](https://go.dev/)

---


<div align="center">

  **Made with ❤️ and Go**

  *If you find this project interesting, consider giving it a ⭐ !*

</div>
