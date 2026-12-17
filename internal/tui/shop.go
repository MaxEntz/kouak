package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// The shop is the coin-operated duck-food dispenser found next to park
// ponds: products sit on spirals behind glass, you pay, the spiral turns
// and the product drops into the tray.

const nestSlotItem = "nest_slot"

type slotItem struct {
	id, name, desc string
	price          int
	art            [3]string
	color          lipgloss.Color
	hunger, happy  float64
	isBooster      bool
}

var itemArt = map[string]struct {
	art   [3]string
	color lipgloss.Color
}{
	"pain":       {[3]string{" .---. ", "(_____)", "       "}, "#D9A45B"},
	"graines":    {[3]string{"  _,_  ", " /:::\\ ", " \\___/ "}, "#E8D28A"},
	"ver":        {[3]string{" ,---. ", " |s~s| ", " `---' "}, "#D98C8C"},
	"petitspois": {[3]string{"  ___  ", " (ooo) ", "  `-'  "}, "#7CC243"},
	"salade":     {[3]string{" \\|%|/ ", " (%%%) ", "  `-'  "}, "#9BD35A"},
	"caviar":     {[3]string{" .===. ", " |:::| ", " `===' "}, "#B8B8C8"},
	"mare":       {[3]string{" ┌───┐ ", " │MAR│ ", " └───┘ "}, "#5FAFFF"},
	"etang":      {[3]string{" ┌───┐ ", " │ETG│ ", " └───┘ "}, "#5FD75F"},
	"ocean":      {[3]string{" ┌───┐ ", " │OCN│ ", " └───┘ "}, "#AF5FFF"},
}

func machineItems() []slotItem {
	var out []slotItem
	for _, f := range game.Foods {
		a := itemArt[f.ID]
		out = append(out, slotItem{id: f.ID, name: f.Name, desc: f.Desc, price: f.Price, art: a.art, color: a.color, hunger: f.Hunger, happy: f.Happiness})
	}
	for _, b := range game.Boosters {
		a := itemArt[b.ID]
		out = append(out, slotItem{id: b.ID, name: b.Name, desc: b.Desc, price: b.Price, art: a.art, color: a.color, isBooster: true})
	}
	return out
}

// buyAnim plays the purchase: coin, spiral, fall, tray.
type buyAnim struct {
	slot  int
	start int
	qty   int
	price int
}

type boughtMsg struct {
	slot, qty, price int
	text             string
}

const (
	cellW   = 10
	cellH   = 5
	cols    = 3
	glassX  = 2
	glassY  = 3
	machine = glassX + cols*cellW + 1 + 17 // total width
)

func (m Model) updateShop(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := machineItems()
	qty := 1
	switch msg.String() {
	case "left", "h":
		m.shopSel = (m.shopSel + len(items) - 1) % len(items)
		return m, nil
	case "right", "l":
		m.shopSel = (m.shopSel + 1) % len(items)
		return m, nil
	case "up", "k":
		m.shopSel = (m.shopSel + len(items) - cols) % len(items)
		return m, nil
	case "down", "j":
		m.shopSel = (m.shopSel + cols) % len(items)
		return m, nil
	case "n":
		slots := game.StartNestSize
		if m.profile != nil {
			slots = m.profile.NestSlots
		}
		if game.NestSlotPrice(slots) == 0 {
			m.say("Ta mare est déjà au maximum.", false)
			return m, nil
		}
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			_, err := c.Buy(ctx, nestSlotItem, 1)
			return doneMsg{text: "La mare s'agrandit : une place de plus !"}, err
		})
	case "x":
		qty = 10
	case "enter", " ", "b":
	default:
		return m, nil
	}
	it := items[m.shopSel]
	slot := m.shopSel
	m.busy = true
	return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		_, err := c.Buy(ctx, it.id, qty)
		return boughtMsg{slot: slot, qty: qty, price: it.price * qty, text: fmt.Sprintf("%s ×%d tombe dans le bac", it.name, qty)}, err
	})
}

func (m Model) viewShop() string {
	p := m.pal()
	items := machineItems()
	rows := (len(items) + cols - 1) / cols
	h := glassY + rows*cellH + 5
	cv := newCanvas(machine, h, "")

	body := lipgloss.Color("#2F5D3A")    // painted park-green metal
	bodyLit := lipgloss.Color("#4F8A5B") // edge catching the light
	glass := lipgloss.Color("#0E1A14")   // dark glass
	led := lipgloss.Color("#FF6A3D")     // the machine's own LED font
	ledBg := lipgloss.Color("#1A0A06")
	tray := lipgloss.Color("#0A0F0C")

	cv.bg(0, 0, machine, h, body)
	// Title plate, stamped in the metal.
	cv.text(2, 1, "GRAINES POUR CANARDS", "#E9E4C8", true)
	cv.text(24, 1, "· pas de pain !", "#B9C9A8", false)
	for x := 0; x < machine; x++ {
		cv.set(x, 0, '▀', bodyLit, false)
	}

	// Glass with the products.
	gw, gh := cols*cellW+1, rows*cellH
	cv.bg(glassX-1, glassY, glassX+gw, glassY+gh, glass)
	var anim *buyAnim
	if m.buying != nil && m.frame-m.buying.start < 40 {
		anim = m.buying
	}
	inv := map[string]int{}
	if m.profile != nil {
		inv = m.profile.Inventory
	}
	for i, it := range items {
		cx := glassX + (i%cols)*cellW
		cy := glassY + (i/cols)*cellH
		falling := anim != nil && anim.slot == i && m.frame-anim.start >= 5
		if !falling || m.frame-anim.start > 30 {
			for j, l := range it.art {
				cv.sprite(cx+1, cy+j, []string{l}, it.color, true)
			}
		}
		// The spiral; it turns during a purchase.
		coil := "@~@~@~@"
		if anim != nil && anim.slot == i && m.frame-anim.start < 8 {
			coil = []string{"@~@~@~@", "~@~@~@~", "@~@~@~@", "~@~@~@~"}[(m.frame-anim.start)%4]
		}
		cv.text(cx+1, cy+3, coil, "#7A8A80", false)
		cv.text(cx+1, cy+4, fmt.Sprintf("%d◆", it.price), led, false)
		if n := inv[it.id]; n > 0 {
			s := fmt.Sprintf("×%d", n)
			cv.text(cx+9-len([]rune(s)), cy+4, s, "#9FBFA8", false)
		}
		if i == m.shopSel {
			cv.set(cx, cy+1, '▸', p.light, true)
			cv.set(cx+8, cy+1, '◂', p.light, true)
		}
	}

	// Side panel: LED screen, coin slot, buttons.
	sx := glassX + gw + 1
	cv.bg(sx, glassY, sx+15, glassY+3, ledBg)
	sel := items[m.shopSel]
	ledText := truncate(strings.ToUpper(sel.name), 14)
	ledPrice := fmt.Sprintf("%d◆", sel.price)
	if anim != nil {
		if e := m.frame - anim.start; e < 18 {
			ledText, ledPrice = "PAIEMENT…", fmt.Sprintf("-%d◆", anim.price)
		} else {
			ledText, ledPrice = "MERCI !", fmt.Sprintf("×%d", anim.qty)
		}
	}
	cv.text(sx+1, glassY, ledText, led, true)
	cv.text(sx+1, glassY+1, ledPrice, led, false)
	if m.profile != nil {
		cv.text(sx+1, glassY+2, fmt.Sprintf("crédit %d", m.profile.Plumes), "#B04A2A", false)
	}
	cv.text(sx+5, glassY+5, "┌─┐", "#C8D2C0", false)
	cv.text(sx+5, glassY+6, "│ │", "#C8D2C0", false)
	cv.text(sx+5, glassY+7, "└─┘", "#C8D2C0", false)
	cv.text(sx+2, glassY+8, "insérer ◆", "#B9C9A8", false)
	if anim != nil && m.frame-anim.start < 5 {
		cv.set(sx+6, glassY+3+m.frame-anim.start, '◆', "#FFD54A", true)
	}
	cv.text(sx+1, glassY+10, "[entrée] ×1", "#E9E4C8", false)
	cv.text(sx+1, glassY+11, "[x] ×10", "#E9E4C8", false)

	// The product falling to the tray.
	trayY := glassY + gh + 1
	if anim != nil {
		e := m.frame - anim.start
		cx := glassX + (anim.slot%cols)*cellW
		cy := glassY + (anim.slot/cols)*cellH
		if e >= 5 {
			y := min(cy+(e-5), trayY)
			art := items[anim.slot].art
			cv.sprite(cx+1, y, []string{art[0], art[1]}, items[anim.slot].color, true)
			if y == trayY {
				cv.text(glassX+gw-10, trayY+2, "clonk.", "#6F7F74", false)
			}
		}
	}
	cv.bg(glassX+2, trayY, glassX+gw-2, trayY+3, tray)
	cv.text(glassX+2, trayY+3, strings.Repeat("▔", gw-4), bodyLit, false)

	return columns(3, cv.String(), m.shopSide(p, sel))
}

func (m Model) shopSide(p hourPalette, it slotItem) string {
	ink := lipgloss.NewStyle().Foreground(p.ink)
	faint := lipgloss.NewStyle().Foreground(p.faint)
	light := lipgloss.NewStyle().Foreground(p.light).Bold(true)
	have := 0
	slots := game.StartNestSize
	if m.profile != nil {
		have = m.profile.Inventory[it.id]
		slots = m.profile.NestSlots
	}
	var lines []string
	lines = append(lines, lipgloss.NewStyle().Foreground(it.color).Bold(true).Render(it.name), "")
	lines = append(lines, ink.Width(44).Render(it.desc), "")
	if !it.isBooster {
		lines = append(lines, effectBar("satiété", it.hunger, p), effectBar("humeur ", it.happy, p), "")
	} else if b, ok := game.BoosterByID(it.id); ok {
		lines = append(lines, ink.Render(fmt.Sprintf("%d cartes", b.Cards)), ratesLine(*b), "")
	}
	lines = append(lines, faint.Render(fmt.Sprintf("dans ta poche : %d", have)))
	lines = append(lines, "", light.Render("Agrandir la mare"))
	if price := game.NestSlotPrice(slots); price > 0 {
		lines = append(lines, faint.Render(fmt.Sprintf("%d → %d places pour %d◆", slots, slots+1, price))+"  "+key("n", "acheter"))
	} else {
		lines = append(lines, faint.Render(fmt.Sprintf("%d places, c'est le maximum", slots)))
	}
	lines = append(lines, "", help(key("←→↑↓", "choisir"), key("entrée", "×1"), key("x", "×10")))
	return strings.Join(lines, "\n")
}

// effectBar shows a food's effect as a gauge centered on zero.
func effectBar(label string, v float64, p hourPalette) string {
	const half = 10
	n := int(v / 100 * half * 2)
	n = max(-half, min(half, n))
	if v > 0 && n == 0 {
		n = 1
	}
	if v < 0 && n == 0 {
		n = -1
	}
	left, right := strings.Repeat(" ", half), strings.Repeat(" ", half)
	if n < 0 {
		left = strings.Repeat(" ", half+n) + sBad.Render(strings.Repeat("▇", -n))
	} else if n > 0 {
		right = sGood.Render(strings.Repeat("▇", n)) + strings.Repeat(" ", half-n)
	}
	faint := lipgloss.NewStyle().Foreground(p.faint)
	return faint.Render(label+" ") + left + faint.Render("│") + right + lipgloss.NewStyle().Foreground(p.ink).Render(fmt.Sprintf(" %+.0f", v))
}
