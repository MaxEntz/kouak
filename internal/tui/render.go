package tui

import (
	"fmt"
	"strings"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/charmbracelet/lipgloss"
)

func species(id string) *game.Species {
	if s, ok := game.SpeciesByID(id); ok {
		return s
	}
	s, _ := game.SpeciesByID(game.StarterSpecies)
	return s
}

func kouakName(k api.Kouak) string {
	if k.Nickname != "" {
		return k.Nickname
	}
	return species(k.Species).Name
}

// drawKouak renders the colored ASCII art of a kouak with its level effects.
// Every line is exactly game.ArtWidth cells wide, plus one effect line on top.
func drawKouak(sp *game.Species, level int, shiny bool, mood game.Mood, frame int) string {
	color := sp.Color
	if shiny {
		color = rainbow[(frame/2)%len(rainbow)]
	}
	st := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	if game.HasEffect(level, "aura") {
		st = st.Bold(true)
	}
	lines := game.Art(sp, game.ArtOptions{Frame: frame, Mood: mood, Level: level})
	out := make([]string, 0, len(lines)+1)
	out = append(out, effectLine(level, shiny, mood, frame))
	for i, l := range lines {
		if i == 0 && game.HasEffect(level, "couronne") {
			out = append(out, lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD700")).Bold(true).Render(l))
			continue
		}
		out = append(out, st.Render(l))
	}
	return strings.Join(out, "\n")
}

// effectLine draws bubbles (level 3+) and shiny sparkles above the kouak.
func effectLine(level int, shiny bool, mood game.Mood, frame int) string {
	line := []rune(strings.Repeat(" ", game.ArtWidth))
	happy := mood == "" || mood == game.MoodRavi || mood == game.MoodContent
	if game.HasEffect(level, "bulles") && happy {
		pos := [][]int{{9, 3}, {10, 5}, {8, 1}, {11, 4}}[(frame/3)%4]
		for i, p := range pos {
			line[p] = []rune("°o")[i%2]
		}
	}
	if shiny {
		line[(frame/2)%game.ArtWidth] = '✦'
	}
	s := string(line)
	if shiny {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD700")).Render(s)
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#87D7FF")).Render(s)
}

// kouakCard is the nest card of one kouak.
func kouakCard(k api.Kouak, selected bool, frame int) string {
	sp := species(k.Species)
	mood := game.Mood(k.Mood)
	head := rarityStyle(sp.Rarity).Render(fmt.Sprintf("Niv.%d", k.Level))
	if k.Shiny {
		head += " " + lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD700")).Render("✦")
	}
	name := truncate(kouakName(k), 16)
	// Cri effect: shout the catchphrase for ~2s every ~15s.
	if game.HasEffect(k.Level, "cri") && (frame+len(k.Species)*7)%100 < 14 {
		name = sWarn.Render(truncate("« "+sp.Cry+" »", 16))
	} else {
		name = sBold.Render(name)
	}
	body := strings.Join([]string{
		head,
		drawKouak(sp, k.Level, k.Shiny, mood, frame+len(k.Species)),
		name,
		"Faim   " + bar(k.Hunger, 9),
		"Humeur " + bar(k.Happiness, 9),
		moodStyle(mood).Render(mood.Label()) + sMuted.Render(fmt.Sprintf("  +%.1f/h", k.IncomeHour)),
	}, "\n")
	border := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1).Width(18)
	switch {
	case selected:
		border = border.BorderForeground(cAccent).Border(lipgloss.ThickBorder())
	case game.HasEffect(k.Level, "aura"):
		border = border.BorderForeground(lipgloss.Color(sp.Rarity.Color()))
	default:
		border = border.BorderForeground(cBorder)
	}
	return border.Render(body)
}

func emptyCard(selected bool) string {
	body := "\n\n\n" + sMuted.Render("  (nid vide)") + "\n\n" + sMuted.Render(" a: installer") + "\n\n\n"
	border := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1).Width(18).BorderForeground(cBorder)
	if selected {
		border = border.BorderForeground(cAccent).Border(lipgloss.ThickBorder())
	}
	return border.Render(body)
}
