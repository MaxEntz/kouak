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

// openState drives the booster opening animation: the pack shakes while
// the server answers, then cards are revealed one by one.
type openState struct {
	booster  *game.Booster
	resp     *api.OpenResponse
	started  int // frame when the request was sent
	revealed int
	flashAt  int // frame of the last reveal, for the rarity flash
	auto     bool
}

const shakeFrames = 10

func (o *openState) step(frame int) {
	if o.resp == nil || frame-o.started < shakeFrames {
		return
	}
	// Commons and uncommons reveal themselves; rarer cards wait for a key press
	// so the player gets the suspense.
	if o.auto && o.revealed < len(o.resp.Cards) && frame-o.flashAt > 5 {
		if species(o.resp.Cards[o.revealed].Species).Rarity < game.Rare {
			o.revealed++
			o.flashAt = frame
		} else {
			o.auto = false
		}
	}
}

func (m Model) updateBoosters(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k", "left", "h":
		m.boosterSel = max(0, m.boosterSel-1)
	case "down", "j", "right", "l":
		m.boosterSel = min(len(game.Boosters)-1, m.boosterSel+1)
	case "enter", "o", " ":
		b := &game.Boosters[m.boosterSel]
		m.opening = &openState{booster: b, started: m.frame, auto: true}
		id := b.ID
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Open(ctx, id)
			return openMsg(r), err
		})
	}
	return m, nil
}

func (m Model) onOpen(r api.OpenResponse) (tea.Model, tea.Cmd) {
	if m.opening == nil {
		return m, nil
	}
	m.opening.resp = &r
	m.opening.flashAt = m.frame
	if m.profile != nil {
		m.profile.Plumes, m.profile.Pity = r.Plumes, r.Pity
	}
	for _, a := range r.Unlocked {
		m.say(fmt.Sprintf("★ Succès « %s » +%d", a.Name, a.Reward), false)
	}
	return m, nil
}

func (m Model) updateOpening(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	o := m.opening
	if o.resp == nil || m.frame-o.started < shakeFrames {
		return m, nil
	}
	switch msg.String() {
	case "a":
		o.auto = true
		return m, nil
	case "esc", "q":
		o.revealed = len(o.resp.Cards)
	}
	if o.revealed < len(o.resp.Cards) {
		o.revealed++
		o.flashAt = m.frame
		return m, nil
	}
	m.opening = nil
	return m, tea.Batch(m.loadProfile(), m.loadNest(), m.loadCollection(), m.loadEvents())
}

// viewBoosters lays the packs side by side on the table; the selected one
// is lifted. Packs owned are free to open, others are paid on the spot.
func (m Model) viewBoosters() string {
	p := m.pal()
	inv := map[string]int{}
	pity := 0
	if m.profile != nil {
		inv, pity = m.profile.Inventory, m.profile.Pity
	}
	faint := lipgloss.NewStyle().Foreground(p.faint)
	ink := lipgloss.NewStyle().Foreground(p.ink)
	var packs []string
	for i, b := range game.Boosters {
		color := itemArt[b.ID].color
		st := lipgloss.NewStyle().Foreground(color)
		if i == m.boosterSel {
			st = st.Bold(true)
		}
		art := []string{
			"╔═══════════╗",
			"║ ≈ KOUAK ≈ ║",
			"║    __     ║",
			"║___( o)>   ║",
			"║\\ <_. )    ║",
			"║ `---'     ║",
			fmt.Sprintf("║%s║", centerText(strings.ToUpper(strings.TrimPrefix(b.Name, "Booster ")), 11)),
			"╚═══════════╝",
		}
		if i == m.boosterSel && m.frame%10 < 5 {
			art[0] = "╔═══✦═══════╗"
		}
		label := faint.Render(fmt.Sprintf("%d◆ · %d cartes", b.Price, b.Cards))
		if n := inv[b.ID]; n > 0 {
			label = lipgloss.NewStyle().Foreground(p.light).Bold(true).Render(fmt.Sprintf("×%d en poche", n))
		}
		block := st.Render(strings.Join(art, "\n")) + "\n" + label
		if i != m.boosterSel {
			block = "\n\n" + block // resting on the table
		}
		packs = append(packs, block)
	}
	sel := game.Boosters[m.boosterSel]
	info := []string{
		"",
		lipgloss.NewStyle().Foreground(itemArt[sel.ID].color).Bold(true).Render(sel.Name) + "  " + ink.Render(sel.Desc),
		ratesLine(sel),
		"",
		faint.Render(fmt.Sprintf("pity %d/%d : au bout, un Légendaire garanti · shiny ✦ 1 chance sur %d par carte · doublon = niveau",
			pity, game.PityThreshold, int(1/game.ShinyChance))),
		"",
		help(key("←→", "choisir"), key("entrée", "déchirer le paquet"), faint.Render("plus de paquets au distributeur (2)")),
	}
	return columns(4, packs...) + "\n" + strings.Join(info, "\n")
}

func centerText(s string, w int) string {
	n := len([]rune(s))
	if n >= w {
		return string([]rune(s)[:w])
	}
	l := (w - n) / 2
	return strings.Repeat(" ", l) + s + strings.Repeat(" ", w-n-l)
}

func ratesLine(b game.Booster) string {
	total := 0.0
	for _, w := range b.Weights {
		total += w
	}
	var parts []string
	for _, r := range game.AllRarities {
		if b.Weights[r] == 0 {
			continue
		}
		parts = append(parts, rarityStyle(r).Render(fmt.Sprintf("%s %.1f%%", r.String(), b.Weights[r]/total*100)))
	}
	return strings.Join(parts, sMuted.Render(" · "))
}

func packArt(frame int, shaking bool) string {
	shift := ""
	if shaking && frame%2 == 0 {
		shift = " "
	}
	lines := []string{
		"╔═══════════╗",
		"║ ≈ KOUAK ≈ ║",
		"║   __      ║",
		"║__( o)>    ║",
		"║\\ <_. )    ║",
		"║ `---'     ║",
		"║  BOOSTER  ║",
		"╚═══════════╝",
	}
	for i := range lines {
		lines[i] = shift + lines[i]
	}
	return sTitle.Render(strings.Join(lines, "\n"))
}

func (m Model) viewOpening() string {
	o := m.opening
	if o.resp == nil || m.frame-o.started < shakeFrames {
		return lipgloss.Place(m.w, 14, lipgloss.Center, lipgloss.Center,
			packArt(m.frame, true)+"\n\n"+sMuted.Render("Ouverture du "+o.booster.Name+"…"))
	}
	cards := make([]string, len(o.resp.Cards))
	for i, c := range o.resp.Cards {
		if i >= o.revealed {
			cards[i] = cardBack(i == o.revealed, m.frame)
			continue
		}
		cards[i] = revealedCard(c, m.frame, i == o.revealed-1 && m.frame-o.flashAt < 8)
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, cards...)
	hint := help(key("espace", "révéler"), key("a", "auto"), key("échap", "tout révéler"))
	if o.revealed >= len(o.resp.Cards) {
		hint = help(key("entrée", "continuer"))
		if o.resp.UsedItem {
			hint = sMuted.Render("Booster gratuit utilisé.  ") + hint
		}
	}
	return lipgloss.Place(m.w, 16, lipgloss.Center, lipgloss.Center, row+"\n\n"+hint)
}

func cardBack(next bool, frame int) string {
	st := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(16).Height(10).
		Align(lipgloss.Center, lipgloss.Center).BorderForeground(cBorder)
	label := sMuted.Render("?")
	if next {
		st = st.BorderForeground(cAccent)
		if frame%6 < 3 {
			label = sTitle.Render("? ? ?")
		} else {
			label = sTitle.Render(" ? ? ")
		}
	}
	return st.Render(label)
}

func revealedCard(c api.Card, frame int, flash bool) string {
	sp := species(c.Species)
	var tag string
	switch {
	case c.New:
		tag = sGood.Render("NOUVEAU !")
	case c.Refund > 0:
		tag = sTitle.Render(fmt.Sprintf("+%d %s (max)", c.Refund, plume))
	case c.LeveledUp:
		tag = sWarn.Render(fmt.Sprintf("Niveau %d ↑", c.Level))
	default:
		tag = sMuted.Render(fmt.Sprintf("doublon (niv.%d)", c.Level))
	}
	shiny := ""
	if c.Shiny {
		shiny = lipgloss.NewStyle().Foreground(lipgloss.Color(rainbow[frame%len(rainbow)])).Bold(true).Render("✦ SHINY ✦")
	}
	body := strings.Join([]string{
		stars(sp.Rarity),
		drawKouak(sp, c.Level, c.Shiny, game.MoodRavi, frame),
		sBold.Render(truncate(sp.Name, 16)),
		rarityStyle(sp.Rarity).Render(sp.Rarity.String()),
		tag + " " + shiny,
	}, "\n")
	st := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(16).Height(10).Align(lipgloss.Center).
		BorderForeground(lipgloss.Color(sp.Rarity.Color()))
	if sp.Rarity >= game.Epic || c.Shiny {
		st = st.Border(lipgloss.DoubleBorder())
		if flash && frame%2 == 0 {
			st = st.BorderForeground(lipgloss.Color("#FFFFFF"))
		}
	}
	return st.Render(body)
}
