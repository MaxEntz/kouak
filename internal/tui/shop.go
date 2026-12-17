package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	tea "github.com/charmbracelet/bubbletea"
)

type shopItem struct {
	id, name, desc string
	price          int
}

const nestSlotItem = "nest_slot"

func (m Model) shopItems() []shopItem {
	var items []shopItem
	for _, f := range game.Foods {
		items = append(items, shopItem{f.ID, f.Name, fmt.Sprintf("faim %+.0f, humeur %+.0f. %s", f.Hunger, f.Happiness, f.Desc), f.Price})
	}
	for _, b := range game.Boosters {
		items = append(items, shopItem{b.ID, b.Name, b.Desc, b.Price})
	}
	slots := game.StartNestSize
	if m.profile != nil {
		slots = m.profile.NestSlots
	}
	if p := game.NestSlotPrice(slots); p > 0 {
		items = append(items, shopItem{nestSlotItem, "Agrandir le nid", fmt.Sprintf("Passe de %d à %d emplacements.", slots, slots+1), p})
	}
	return items
}

func (m Model) updateShop(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.shopItems()
	qty := 1
	switch msg.String() {
	case "up", "k":
		m.shopSel = max(0, m.shopSel-1)
		return m, nil
	case "down", "j":
		m.shopSel = min(len(items)-1, m.shopSel+1)
		return m, nil
	case "x":
		qty = 10
	case "enter", "b":
	default:
		return m, nil
	}
	if m.shopSel >= len(items) {
		return m, nil
	}
	it := items[m.shopSel]
	if it.id == nestSlotItem {
		qty = 1
	}
	m.busy = true
	return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		_, err := c.Buy(ctx, it.id, qty)
		return doneMsg{text: fmt.Sprintf("Acheté : %s x%d", it.name, qty)}, err
	})
}

func (m Model) viewShop() string {
	inv := map[string]int{}
	if m.profile != nil {
		inv = m.profile.Inventory
	}
	var b strings.Builder
	b.WriteString(sTitle.Render("Boutique de la mare") + "\n\n")
	for i, it := range m.shopItems() {
		stock := ""
		if n := inv[it.id]; n > 0 {
			stock = sGood.Render(fmt.Sprintf("  (x%d)", n))
		}
		line := fmt.Sprintf("%-18s %s %5d", it.name, plume, it.price)
		if i == m.shopSel {
			b.WriteString(sSelected.Render("▸ "+line) + stock + "\n")
			b.WriteString("    " + sText.Render(it.desc) + "\n")
		} else {
			b.WriteString("  " + line + stock + "\n")
		}
	}
	b.WriteString("\n" + sMuted.Render("Astuce : le pain ne coûte presque rien, mais rend les kouaks grognons.") + "\n\n")
	b.WriteString(help(key("↑↓", "choisir"), key("entrée", "acheter 1"), key("x", "acheter 10")))
	return b.String()
}
