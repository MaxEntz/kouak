package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/MaxEntz/kouak/internal/game"
	"github.com/charmbracelet/lipgloss"
)

// Palette. Keep colors here so the whole UI stays coherent.
var (
	cAccent = lipgloss.Color("#F5D547") // kouak yellow
	cMuted  = lipgloss.Color("#6C6C6C")
	cText   = lipgloss.Color("#E4E4E4")
	cGood   = lipgloss.Color("#5FD75F")
	cWarn   = lipgloss.Color("#FFAF00")
	cBad    = lipgloss.Color("#FF5F5F")
	cBorder = lipgloss.Color("#3A3A3A")

	sTitle    = lipgloss.NewStyle().Foreground(cAccent).Bold(true)
	sMuted    = lipgloss.NewStyle().Foreground(cMuted)
	sText     = lipgloss.NewStyle().Foreground(cText)
	sBold     = lipgloss.NewStyle().Bold(true)
	sGood     = lipgloss.NewStyle().Foreground(cGood)
	sWarn     = lipgloss.NewStyle().Foreground(cWarn)
	sBad      = lipgloss.NewStyle().Foreground(cBad)
	sKey      = lipgloss.NewStyle().Foreground(cAccent).Bold(true)
	sSelected = lipgloss.NewStyle().Foreground(lipgloss.Color("#000000")).Background(cAccent).Bold(true)
	sTab      = lipgloss.NewStyle().Padding(0, 1).Foreground(cMuted)
	sTabOn    = lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("#000000")).Background(cAccent).Bold(true)
	sBox      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cBorder).Padding(0, 1)
	sPanel    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cBorder).Padding(0, 1)
)

// rainbow is cycled for shiny kouaks.
var rainbow = []string{"#FF5F5F", "#FFAF00", "#F5D547", "#5FD75F", "#5FAFFF", "#AF5FFF", "#FF5FAF"}

const plume = "◆"

func plumes(n int) string { return sTitle.Render(fmt.Sprintf("%s %d", plume, n)) }

func rarityStyle(r game.Rarity) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(r.Color())).Bold(r >= game.Epic)
}

func stars(r game.Rarity) string {
	return rarityStyle(r).Render(strings.Repeat("★", r.Stars()))
}

func key(k, label string) string { return sKey.Render(k) + " " + sMuted.Render(label) }

func help(items ...string) string { return strings.Join(items, sMuted.Render("  ·  ")) }

// bar renders a 0-100 gauge colored by value.
func bar(v float64, width int) string {
	filled := int(v/100*float64(width) + 0.5)
	filled = max(0, min(width, filled))
	st := sGood
	switch {
	case v < 30:
		st = sBad
	case v < 60:
		st = sWarn
	}
	return st.Render(strings.Repeat("█", filled)) + sMuted.Render(strings.Repeat("░", width-filled))
}

func moodStyle(m game.Mood) lipgloss.Style {
	switch m {
	case game.MoodRavi:
		return sGood
	case game.MoodContent:
		return sText
	case game.MoodTriste:
		return sWarn
	}
	return sBad
}

func humanDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh%02d", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%d min", m)
	}
	return fmt.Sprintf("%ds", int(d.Seconds()))
}

func ago(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "à l'instant"
	case d < time.Hour:
		return fmt.Sprintf("il y a %d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("il y a %dh", int(d.Hours()))
	}
	return fmt.Sprintf("il y a %dj", int(d.Hours()/24))
}

// truncate shortens plain text. Never pass it a styled string: it would
// cut through ANSI escape codes.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

const logo = ` _  _____  _   _   _   _  __
| |/ / _ \| | | | /_\ | |/ /
| ' < (_) | |_| |/ _ \| ' <
|_|\_\___/ \___//_/ \_\_|\_\`

// columns lays blocks side by side with a gap. Unlike a literal spacer
// string, the gap is applied to every line of each block.
func columns(gap int, blocks ...string) string {
	for i := 0; i < len(blocks)-1; i++ {
		blocks[i] = lipgloss.NewStyle().PaddingRight(gap).Render(blocks[i])
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, blocks...)
}

func days(n int) string {
	if n <= 1 {
		return fmt.Sprintf("%d jour", n)
	}
	return fmt.Sprintf("%d jours", n)
}
