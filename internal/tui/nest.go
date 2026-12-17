package tui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// nestSlots returns the kouak of each slot (nil when empty).
func (m Model) nestSlots() []*api.Kouak {
	if m.nest == nil {
		return nil
	}
	slots := make([]*api.Kouak, m.nest.Slots)
	for i := range m.nest.Kouaks {
		k := &m.nest.Kouaks[i]
		if k.NestSlot != nil && *k.NestSlot < len(slots) {
			slots[*k.NestSlot] = k
		}
	}
	return slots
}

func (m Model) selectedNestKouak() *api.Kouak {
	slots := m.nestSlots()
	if m.nestSel < len(slots) {
		return slots[m.nestSel]
	}
	return nil
}

func (m Model) updateNest(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	slots := m.nestSlots()
	k := m.selectedNestKouak()
	switch msg.String() {
	case "left", "h":
		m.nestSel = max(0, m.nestSel-1)
	case "right", "l":
		m.nestSel = min(max(len(slots)-1, 0), m.nestSel+1)
	case "c":
		m.busy = true
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Collect(ctx)
			if err == nil && r.Collected == 0 {
				return doneMsg{text: "Rien à récolter pour l'instant."}, nil
			}
			return doneMsg{text: fmt.Sprintf("Tu récoltes %d plumes !", r.Collected)}, err
		})
	case "f":
		if k == nil {
			return m, nil
		}
		m.picker = m.foodPicker(k.Species)
	case "p":
		if k == nil {
			return m, nil
		}
		sp := k.Species
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Pet(ctx, sp)
			return doneMsg{text: r.Message, unlocked: r.Unlocked}, err
		})
	case "a", "enter":
		m.picker = m.assignPicker(m.nestSel)
	case "r":
		if k == nil {
			return m, nil
		}
		m.renaming = true
		m.renameSp = k.Species
		m.rename.SetValue(k.Nickname)
		m.rename.Focus()
	}
	return m, nil
}

func (m Model) foodPicker(sp string) *picker {
	inv := map[string]int{}
	if m.profile != nil {
		inv = m.profile.Inventory
	}
	p := &picker{title: "Nourrir " + kouakName(*m.selectedNestKouak())}
	for _, f := range game.Foods {
		stock := sMuted.Render(fmt.Sprintf("acheter %s %d", plume, f.Price))
		if n := inv[f.ID]; n > 0 {
			stock = sGood.Render(fmt.Sprintf("x%d en stock", n))
		}
		label := fmt.Sprintf("%-14s faim %+3.0f  humeur %+3.0f   %s", f.Name, f.Hunger, f.Happiness, stock)
		p.items = append(p.items, pickItem{label: label, value: f.ID})
	}
	p.sel = 1 // graines
	p.onChoose = func(m Model, it pickItem) (Model, tea.Cmd) {
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Feed(ctx, sp, it.value)
			return doneMsg{text: r.Message, unlocked: r.Unlocked}, err
		})
	}
	return p
}

func (m Model) assignPicker(slot int) *picker {
	p := &picker{title: fmt.Sprintf("Installer un kouak dans l'emplacement %d", slot+1)}
	ks := append([]api.Kouak(nil), m.collection...)
	sort.SliceStable(ks, func(i, j int) bool {
		a, b := species(ks[i].Species), species(ks[j].Species)
		if a.Rarity != b.Rarity {
			return a.Rarity > b.Rarity
		}
		return ks[i].Level > ks[j].Level
	})
	p.items = append(p.items, pickItem{label: sMuted.Render("(vider l'emplacement)"), value: ""})
	for _, k := range ks {
		sp := species(k.Species)
		where := sMuted.Render("réserve")
		if k.NestSlot != nil {
			where = sWarn.Render(fmt.Sprintf("nid #%d", *k.NestSlot+1))
		}
		shiny := ""
		if k.Shiny {
			shiny = " ✦"
		}
		label := fmt.Sprintf("%-20s %s niv.%-2d %s%s", truncate(kouakName(k), 20), stars(sp.Rarity), k.Level, where, shiny)
		p.items = append(p.items, pickItem{label: label, value: k.Species})
	}
	p.onChoose = func(m Model, it pickItem) (Model, tea.Cmd) {
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			_, err := c.Assign(ctx, slot, it.value)
			return doneMsg{text: "Nid réorganisé."}, err
		})
	}
	return p
}

func (m Model) viewNest() string {
	if m.nest == nil {
		return sMuted.Render("\n  Chargement du nid…")
	}
	slots := m.nestSlots()
	cards := make([]string, len(slots))
	for i, k := range slots {
		if k == nil {
			cards[i] = emptyCard(i == m.nestSel)
		} else {
			cards[i] = kouakCard(*k, i == m.nestSel, m.frame)
		}
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, cards...)

	var info []string
	info = append(info, fmt.Sprintf("%s à récolter  %s", plumes(m.nest.Pending), sMuted.Render("(c pour récolter)")))
	if m.profile != nil {
		kod := species(m.profile.KouakOfDay)
		info = append(info, sMuted.Render("Kouak du jour (x3 en booster) : ")+rarityStyle(kod.Rarity).Render(kod.Name))
	}
	if k := m.selectedNestKouak(); k != nil {
		sp := species(k.Species)
		pet := sGood.Render("prêt pour un câlin")
		if wait := time.Until(k.CanPetAt); wait > 0 {
			pet = sMuted.Render("câlin dans " + humanDuration(wait))
		}
		info = append(info, "",
			sBold.Render(kouakName(*k))+"  "+stars(sp.Rarity)+" "+rarityStyle(sp.Rarity).Render(sp.Rarity.String())+"  "+sMuted.Render(sp.Element.Icon()),
			sMuted.Render(sp.Desc),
			pet+"   "+effectsLine(k.Level))
		if game.Mood(k.Mood) == game.MoodBoude {
			info = append(info, sBad.Render("Il boude ! Il ne produit plus rien. Nourris-le et fais-lui un câlin."))
		} else if game.Mood(k.Mood) == game.MoodTriste {
			info = append(info, sWarn.Render("Il est triste : sa production est divisée par deux."))
		}
	}
	keys := help(key("←→", "choisir"), key("f", "nourrir"), key("p", "câlin"), key("c", "récolter"), key("a", "installer"), key("r", "renommer"))
	return row + "\n" + strings.Join(info, "\n") + "\n\n" + keys
}

func effectsLine(level int) string {
	var parts []string
	for _, e := range game.Effects {
		if level >= e.Level {
			parts = append(parts, sGood.Render(e.Name))
		} else {
			parts = append(parts, sMuted.Render(fmt.Sprintf("%s (niv.%d)", e.Name, e.Level)))
		}
	}
	return strings.Join(parts, sMuted.Render(" · "))
}
