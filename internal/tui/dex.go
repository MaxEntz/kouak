package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) owned() map[string]api.Kouak {
	out := make(map[string]api.Kouak, len(m.collection))
	for _, k := range m.collection {
		out[k.Species] = k
	}
	return out
}

func (m Model) updateDex(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		m.dexSel = max(0, m.dexSel-1)
	case "down", "j":
		m.dexSel = min(len(game.Catalog)-1, m.dexSel+1)
	case "pgup":
		m.dexSel = max(0, m.dexSel-10)
	case "pgdown":
		m.dexSel = min(len(game.Catalog)-1, m.dexSel+10)
	case "r":
		if k, ok := m.owned()[game.Catalog[m.dexSel].ID]; ok {
			m.renaming = true
			m.renameSp = k.Species
			m.rename.SetValue(k.Nickname)
			m.rename.Focus()
		}
	case "n":
		// Put the selected kouak in the first free nest slot (or slot 1).
		k, ok := m.owned()[game.Catalog[m.dexSel].ID]
		if !ok || k.NestSlot != nil {
			return m, nil
		}
		slot := 0
		for i, s := range m.nestSlots() {
			if s == nil {
				slot = i
				break
			}
		}
		sp := k.Species
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			_, err := c.Assign(ctx, slot, sp)
			return doneMsg{text: fmt.Sprintf("%s rejoint le nid (emplacement %d).", species(sp).Name, slot+1)}, err
		})
	}
	return m, nil
}

func (m Model) viewDex() string {
	owned := m.owned()
	height := max(8, m.h-9)
	start := max(0, min(m.dexSel-height/2, len(game.Catalog)-height))
	var list []string
	list = append(list, sTitle.Render(fmt.Sprintf("Carnet d'ornithologue  %d/%d", len(owned), len(game.Catalog))))
	for i := start; i < len(game.Catalog) && i < start+height-1; i++ {
		sp := &game.Catalog[i]
		k, ok := owned[sp.ID]
		name := "???"
		extra := ""
		if ok {
			name = sp.Name
			extra = fmt.Sprintf("niv.%d", k.Level)
			if k.Shiny {
				extra += " ✦"
			}
		}
		line := fmt.Sprintf("%02d %-18s %-9s", i+1, truncate(name, 18), extra)
		switch {
		case i == m.dexSel:
			line = sSelected.Render(line)
		case ok:
			line = rarityStyle(sp.Rarity).Render(line)
		default:
			line = sMuted.Render(line)
		}
		list = append(list, line)
	}
	left := strings.Join(list, "\n")
	return columns(2, left, m.dexDetail(owned))
}

func (m Model) dexDetail(owned map[string]api.Kouak) string {
	sp := &game.Catalog[m.dexSel]
	k, ok := owned[sp.ID]
	if !ok {
		return notebookPage(48).Render(strings.Join([]string{
			sMuted.Render("Espèce inconnue"),
			"",
			sMuted.Render(strings.Join(game.Silhouette(), "\n")),
			"",
			stars(sp.Rarity) + " " + rarityStyle(sp.Rarity).Render(sp.Rarity.String()),
			sMuted.Render("Ouvre des boosters pour la découvrir !"),
		}, "\n"))
	}
	next := ""
	if k.Level < game.MaxLevel {
		need := game.PointsForLevel(k.Level + 1)
		next = fmt.Sprintf("Prochain niveau : %d/%d points de doublon (%d par doublon)", k.Points, need, sp.Rarity.DupeValue())
	} else {
		next = sTitle.Render("Niveau maximum ! Les doublons sont remboursés en plumes.")
	}
	where := "dort dans la réserve  " + sMuted.Render("(n : installer au nid)")
	if k.NestSlot != nil {
		where = fmt.Sprintf("vit dans le nid (emplacement %d)", *k.NestSlot+1)
	}
	title := sBold.Render(sp.Name)
	if k.Nickname != "" {
		title = sBold.Render(k.Nickname) + sMuted.Render(" ("+sp.Name+")")
	}
	var effects []string
	for _, e := range game.Effects {
		mark, st := "○", sMuted
		if k.Level >= e.Level {
			mark, st = "●", sGood
		}
		effects = append(effects, st.Render(fmt.Sprintf("%s niv.%-2d %s — %s", mark, e.Level, e.Name, e.Desc)))
	}
	income := game.IncomePerHour(sp.Rarity, k.Level, k.Shiny, game.MoodContent)
	power := game.Fighter{Species: sp, Level: k.Level, Shiny: k.Shiny, Mood: game.MoodContent}.Power()
	return notebookPage(60).Render(strings.Join([]string{
		title,
		drawKouak(sp, k.Level, k.Shiny, "", m.frame),
		stars(sp.Rarity) + " " + rarityStyle(sp.Rarity).Render(sp.Rarity.String()) + "   " + sMuted.Render(sp.Element.Icon()),
		sMuted.Render(sp.Desc),
		sWarn.Render("« " + sp.Cry + " »"),
		"",
		fmt.Sprintf("Niveau %d   copies obtenues : %d", k.Level, k.Copies),
		next,
		fmt.Sprintf("Production : %.1f plumes/h (content)   Puissance : %.1f", income, power),
		where,
		"",
		strings.Join(effects, "\n"),
		"",
		help(key("↑↓", "parcourir"), key("n", "au nid"), key("r", "renommer")),
	}, "\n"))
}

// notebookPage looks like a page of the birdwatcher's notebook: a double
// rule on the left for the binding, no box.
func notebookPage(w int) lipgloss.Style {
	return lipgloss.NewStyle().Width(w).PaddingLeft(2).
		Border(lipgloss.Border{Left: "║"}, false, false, false, true).BorderForeground(cBorder)
}
