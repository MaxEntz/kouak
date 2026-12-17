package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// hourPalette is the pond lit at a given time of day. The whole UI takes
// its colors from it, so the screen tells the player what time it is at
// the pond: the colors are information, not decoration.
type hourPalette struct {
	name    string
	sky     lipgloss.Color
	water   lipgloss.Color
	deep    lipgloss.Color // second water band, further away
	ripple  lipgloss.Color
	reed    lipgloss.Color
	light   lipgloss.Color // sun or moon
	glint   lipgloss.Color // its reflection on the water
	ink     lipgloss.Color // main text on the water
	faint   lipgloss.Color // secondary text
	isNight bool
}

var palettes = map[string]hourPalette{
	"aube": {name: "aube", sky: "#4A3B52", water: "#2D4B57", deep: "#27414C", ripple: "#7E9BA6",
		reed: "#6E7D45", light: "#F2A07B", glint: "#E8A48A", ink: "#F3E3D8", faint: "#A99AA6"},
	"jour": {name: "jour", sky: "#6C9DB4", water: "#2E6B5E", deep: "#285E53", ripple: "#8CC7B5",
		reed: "#7FA03A", light: "#FFE27A", glint: "#D9F2E4", ink: "#F4FBF6", faint: "#A8CFC2"},
	"crépuscule": {name: "crépuscule", sky: "#5C2E46", water: "#3B2C4E", deep: "#332645", ripple: "#9C6E8E",
		reed: "#5F5A3A", light: "#FF8E4A", glint: "#F39A5E", ink: "#F7E1D2", faint: "#B48FA6"},
	"nuit": {name: "nuit", sky: "#0A0F1E", water: "#0F1D2E", deep: "#0C1726", ripple: "#33506D",
		reed: "#33452C", light: "#EDEBD7", glint: "#8FA7BF", ink: "#DCE6F0", faint: "#6F86A0", isNight: true},
}

func paletteAt(t time.Time) hourPalette {
	switch h := t.Hour(); {
	case h >= 5 && h < 8:
		return palettes["aube"]
	case h >= 8 && h < 18:
		return palettes["jour"]
	case h >= 18 && h < 21:
		return palettes["crépuscule"]
	}
	return palettes["nuit"]
}

// pal is the palette of now. KOUAK_HOUR=0-23 forces an hour (handy to
// check the four looks without waiting).
func (m Model) pal() hourPalette {
	t := time.Now()
	if m.forceHour >= 0 {
		t = time.Date(t.Year(), t.Month(), t.Day(), m.forceHour, 30, 0, 0, t.Location())
	}
	return paletteAt(t)
}

// skyPos returns where the sun (day) or the moon (night) sits across the
// sky, from 0 (left) to 1 (right), following the real local hour.
func skyPos(t time.Time, h int) float64 {
	m := float64(h*60 + t.Minute())
	if h >= 6 && h < 21 { // sun from 6:00 to 21:00
		return (m - 360) / (15 * 60)
	}
	if h >= 21 { // moon from 21:00 to 6:00
		return (m - 21*60) / (9 * 60)
	}
	return (m + 3*60) / (9 * 60)
}

// bigDigits draws a number in a three-row block font, with thin gaps
// between groups of thousands.
var digitFont = map[rune][3]string{
	'0': {"█▀█", "█ █", "▀▀▀"},
	'1': {"▀█ ", " █ ", "▀▀▀"},
	'2': {"▀▀█", "█▀▀", "▀▀▀"},
	'3': {"▀▀█", " ▀█", "▀▀▀"},
	'4': {"█ █", "▀▀█", "  ▀"},
	'5': {"█▀▀", "▀▀█", "▀▀▀"},
	'6': {"█▀▀", "█▀█", "▀▀▀"},
	'7': {"▀▀█", "  █", "  ▀"},
	'8': {"█▀█", "█▀█", "▀▀▀"},
	'9': {"█▀█", "▀▀█", "▀▀▀"},
	' ': {"  ", "  ", "  "},
}

func bigNumber(n int) [3]string {
	s := groupThousands(n)
	var rows [3]string
	for _, r := range s {
		g, ok := digitFont[r]
		if !ok {
			continue
		}
		for i := range rows {
			rows[i] += g[i] + " "
		}
	}
	return rows
}

func groupThousands(n int) string {
	s := fmt.Sprint(n)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	return strings.Join(append([]string{s}, parts...), " ")
}
