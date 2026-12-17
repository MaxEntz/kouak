package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// canvas is a grid of colored cells used to draw scenes (the pond, the
// vending machine) where things overlap and move, which lipgloss layout
// alone cannot do.
type canvas struct {
	w, h  int
	cells []cell
}

type cell struct {
	r    rune
	fg   lipgloss.Color
	bg   lipgloss.Color
	bold bool
}

func newCanvas(w, h int, bg lipgloss.Color) *canvas {
	w, h = max(w, 1), max(h, 1)
	cv := &canvas{w: w, h: h, cells: make([]cell, w*h)}
	for i := range cv.cells {
		cv.cells[i] = cell{r: ' ', bg: bg}
	}
	return cv
}

func (cv *canvas) in(x, y int) bool { return x >= 0 && y >= 0 && x < cv.w && y < cv.h }

func (cv *canvas) at(x, y int) *cell { return &cv.cells[y*cv.w+x] }

// set draws a rune, keeping the background of the cell.
func (cv *canvas) set(x, y int, r rune, fg lipgloss.Color, bold bool) {
	if !cv.in(x, y) {
		return
	}
	c := cv.at(x, y)
	c.r, c.fg, c.bold = r, fg, bold
}

// bg paints the background of a rectangle.
func (cv *canvas) bg(x0, y0, x1, y1 int, bg lipgloss.Color) {
	for y := max(0, y0); y < min(cv.h, y1); y++ {
		for x := max(0, x0); x < min(cv.w, x1); x++ {
			cv.at(x, y).bg = bg
		}
	}
}

// text writes a string; spaces are written too (they erase).
func (cv *canvas) text(x, y int, s string, fg lipgloss.Color, bold bool) {
	for _, r := range s {
		cv.set(x, y, r, fg, bold)
		x++
	}
}

// sprite writes lines, leaving cells under spaces untouched (transparent).
func (cv *canvas) sprite(x, y int, lines []string, fg lipgloss.Color, bold bool) {
	for dy, l := range lines {
		dx := 0
		for _, r := range l {
			if r != ' ' {
				cv.set(x+dx, y+dy, r, fg, bold)
			}
			dx++
		}
	}
}

// String renders the canvas, grouping runs of identical style.
func (cv *canvas) String() string {
	var b strings.Builder
	for y := 0; y < cv.h; y++ {
		if y > 0 {
			b.WriteByte('\n')
		}
		start := 0
		for x := 1; x <= cv.w; x++ {
			if x < cv.w && sameStyle(cv.at(start, y), cv.at(x, y)) {
				continue
			}
			var run strings.Builder
			for i := start; i < x; i++ {
				run.WriteRune(cv.at(i, y).r)
			}
			c := cv.at(start, y)
			st := lipgloss.NewStyle().Background(c.bg).Bold(c.bold)
			if c.fg != "" {
				st = st.Foreground(c.fg)
			}
			b.WriteString(st.Render(run.String()))
			start = x
		}
	}
	return b.String()
}

func sameStyle(a, b *cell) bool { return a.fg == b.fg && a.bg == b.bg && a.bold == b.bold }

// mirror flips ASCII art horizontally so a kouak can face left.
func mirror(lines []string) []string {
	swap := map[rune]rune{'(': ')', ')': '(', '<': '>', '>': '<', '/': '\\', '\\': '/', '[': ']', ']': '[', '{': '}', '}': '{', '`': '\'', '\'': '`'}
	w := 0
	for _, l := range lines {
		w = max(w, len([]rune(l)))
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		r := []rune(l + strings.Repeat(" ", w-len([]rune(l))))
		for a, b := 0, len(r)-1; a < b; a, b = a+1, b-1 {
			r[a], r[b] = r[b], r[a]
		}
		for j, c := range r {
			if s, ok := swap[c]; ok {
				r[j] = s
			}
		}
		out[i] = string(r)
	}
	return out
}
