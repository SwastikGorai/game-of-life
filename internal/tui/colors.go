package tui

type ColorScheme struct {
	Name       string
	Desc       string
	Header     string
	StatusRun  string
	StatusIdle string
	Controls   string
	Warning    string
	Dead       string
	Alive      string
	AliveFresh string
	Cursor     string
	Reset      string
	Dim        string
	Bold       string
	Underline  string
	Blink      string
}

const (
	ansiReset     = "\x1b[0m"
	ansiDim       = "\x1b[2m"
	ansiBold      = "\x1b[1m"
	ansiBlink     = "\x1b[5m"
	ansiUnderline = "\x1b[4m"
)

var (
	neonScheme = ColorScheme{
		Name:       "Neon",
		Desc:       "laser grid, arcade glow,high energy",
		Header:     "\x1b[38;5;45m",
		StatusRun:  "\x1b[38;5;48m",
		StatusIdle: "\x1b[38;5;201m",
		Controls:   "\x1b[38;5;51m",
		Warning:    "\x1b[38;5;214m",
		Dead:       "\x1b[38;5;240m",
		Alive:      "\x1b[38;5;51m",
		AliveFresh: "\x1b[38;5;200m",
		Cursor:     "\x1b[38;5;226m",
		Reset:      ansiReset,
		Dim:        ansiDim,
		Bold:       ansiBold,
		Underline:  ansiUnderline,
		Blink:      ansiBlink,
	}
	amberScheme = ColorScheme{
		Name:       "Amber CRT",
		Desc:       "retro terminal warmth, soft burn-in vibes",
		Header:     "\x1b[38;5;214m",
		StatusRun:  "\x1b[38;5;208m",
		StatusIdle: "\x1b[38;5;172m",
		Controls:   "\x1b[38;5;214m",
		Warning:    "\x1b[38;5;203m",
		Dead:       "\x1b[38;5;238m",
		Alive:      "\x1b[38;5;214m",
		AliveFresh: "\x1b[38;5;220m",
		Cursor:     "\x1b[38;5;226m",
		Reset:      ansiReset,
		Dim:        ansiDim,
		Bold:       ansiBold,
		Underline:  ansiUnderline,
		Blink:      ansiBlink,
	}
	iceScheme = ColorScheme{
		Name:       "Ice",
		Desc:       "cold light, crisp edges, polar calm",
		Header:     "\x1b[38;5;81m",
		StatusRun:  "\x1b[38;5;45m",
		StatusIdle: "\x1b[38;5;75m",
		Controls:   "\x1b[38;5;117m",
		Warning:    "\x1b[38;5;203m",
		Dead:       "\x1b[38;5;238m",
		Alive:      "\x1b[38;5;81m",
		AliveFresh: "\x1b[38;5;159m",
		Cursor:     "\x1b[38;5;255m",
		Reset:      ansiReset,
		Dim:        ansiDim,
		Bold:       ansiBold,
		Underline:  ansiUnderline,
		Blink:      ansiBlink,
	}
	monoScheme = ColorScheme{
		Name:       "Mono",
		Desc:       "minimal noise, clean contrast, no fuss",
		Header:     "\x1b[37m",
		StatusRun:  "\x1b[97m",
		StatusIdle: "\x1b[37m",
		Controls:   "\x1b[37m",
		Warning:    "\x1b[91m",
		Dead:       "\x1b[90m",
		Alive:      "\x1b[97m",
		AliveFresh: "\x1b[97m",
		Cursor:     "\x1b[93m",
		Reset:      ansiReset,
		Dim:        ansiDim,
		Bold:       ansiBold,
		Underline:  ansiUnderline,
		Blink:      ansiBlink,
	}
)

func Schemes() []ColorScheme {
	return []ColorScheme{neonScheme, amberScheme, iceScheme, monoScheme}
}
