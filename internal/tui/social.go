package tui

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var boards = []struct{ id, name, unit string }{
	{api.BoardScore, "Score", "pts"},
	{api.BoardCollection, "Collection", "espèces"},
	{api.BoardTrophies, "Trophées", "♛"},
	{api.BoardStreak, "Série", "jours"},
}

// ---------- Classement ----------

func (m Model) updateBoard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	n := 0
	if m.board != nil {
		n = len(m.board.Entries)
	}
	switch msg.String() {
	case "left", "h":
		m.boardBy = (m.boardBy + len(boards) - 1) % len(boards)
		m.boardSel = 0
		return m, m.loadBoard()
	case "right", "l":
		m.boardBy = (m.boardBy + 1) % len(boards)
		m.boardSel = 0
		return m, m.loadBoard()
	case "up", "k":
		m.boardSel = max(0, m.boardSel-1)
	case "down", "j":
		m.boardSel = min(max(n-1, 0), m.boardSel+1)
	case "enter", "v":
		if n == 0 {
			return m, nil
		}
		return m, m.visit(m.board.Entries[m.boardSel].Username)
	}
	return m, nil
}

func (m Model) visit(name string) tea.Cmd {
	return m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		r, err := c.Player(ctx, name)
		return playerMsg(r), err
	})
}

func (m Model) viewBoard() string {
	var tabs []string
	for i, b := range boards {
		if i == m.boardBy {
			tabs = append(tabs, sTabOn.Render(b.name))
		} else {
			tabs = append(tabs, sTab.Render(b.name))
		}
	}
	out := []string{strings.Join(tabs, " "), ""}
	if m.board == nil {
		return strings.Join(append(out, sMuted.Render("Chargement…")), "\n")
	}
	unit := boards[m.boardBy].unit
	me := ""
	if m.profile != nil {
		me = m.profile.Username
	}
	height := max(5, m.h-12)
	start := max(0, min(m.boardSel-height/2, len(m.board.Entries)-height))
	for i := start; i < len(m.board.Entries) && i < start+height; i++ {
		e := m.board.Entries[i]
		medal := " "
		switch e.Rank {
		case 1:
			medal = sTitle.Render("♛")
		case 2:
			medal = sText.Render("♛")
		case 3:
			medal = sWarn.Render("♛")
		}
		champ := ""
		if e.Champion != "" {
			sp := species(e.Champion)
			champ = rarityStyle(sp.Rarity).Render(sp.Name)
		}
		line := fmt.Sprintf("%s %3d. %-16s %7d %-7s ", medal, e.Rank, e.Username, e.Value, unit)
		switch {
		case i == m.boardSel:
			line = sSelected.Render(line)
		case e.Username == me:
			line = sTitle.Render(line)
		}
		out = append(out, line+champ)
	}
	if m.board.Me != nil {
		out = append(out, "", sMuted.Render(fmt.Sprintf("Toi : %de avec %d %s", m.board.Me.Rank, m.board.Me.Value, unit)))
	}
	out = append(out, "", help(key("←→", "catégorie"), key("↑↓", "choisir"), key("entrée", "visiter le nid")))
	return strings.Join(out, "\n")
}

// ---------- Visite ----------

func (m Model) updateVisit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	v := m.visiting
	switch msg.String() {
	case "esc", "q", "backspace":
		m.visiting = nil
	case "c":
		if !v.CanCoucou {
			m.say("Pas de coucou possible ici aujourd'hui.", true)
			return m, nil
		}
		v.CanCoucou = false
		name := v.Username
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Coucou(ctx, name)
			return doneMsg{text: fmt.Sprintf("%s (+%d %s)", r.Message, r.Gained, plume), unlocked: r.Unlocked}, err
		})
	case "d":
		name := v.Username
		m.visiting = nil
		m.tab = tabDuels
		return m, m.duel(name)
	}
	return m, nil
}

func (m Model) viewVisit() string {
	v := m.visiting
	head := sTitle.Render("Nid de "+v.Username) + "  " + sMuted.Render(fmt.Sprintf(
		"score %d · ♛ %d · %d espèces · série %dj · inscrit %s", v.Score, v.Trophies, v.Unique, v.Streak, ago(v.CreatedAt)))
	var cards []string
	for _, k := range v.Nest {
		cards = append(cards, kouakCard(k, false, m.frame))
	}
	row := sMuted.Render("Son nid est vide.")
	if len(cards) > 0 {
		row = lipgloss.JoinHorizontal(lipgloss.Top, cards...)
	}
	coucou := key("c", "faire coucou (+humeur pour ses kouaks, +plumes pour toi)")
	if !v.CanCoucou {
		coucou = sMuted.Render("coucou déjà fait aujourd'hui")
	}
	isMe := m.profile != nil && m.profile.Username == v.Username
	actions := help(coucou, key("d", "défier en duel"), key("échap", "retour"))
	if isMe {
		actions = help(key("échap", "retour"))
	}
	return head + "\n\n" + row + "\n\n" + actions
}

// ---------- Duels ----------

// duelAnim reveals the rounds of the last duel one by one.
type duelAnim struct {
	duel    api.Duel
	started int
	shown   int
}

func (d *duelAnim) step(frame int) {
	d.shown = min(len(d.duel.Rounds), (frame-d.started)/8)
}

func (m Model) opponents() []api.LeaderboardEntry {
	if m.board == nil {
		return nil
	}
	var out []api.LeaderboardEntry
	for _, e := range m.board.Entries {
		if m.profile == nil || e.Username != m.profile.Username {
			out = append(out, e)
		}
	}
	return out
}

func (m Model) duel(opponent string) tea.Cmd {
	champ := m.champion
	return m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		r, err := c.Duel(ctx, opponent, champ)
		return duelMsg(r), err
	})
}

func (m Model) onDuel(r api.DuelResponse) (tea.Model, tea.Cmd) {
	m.lastDuel = &duelAnim{duel: r.Duel, started: m.frame}
	for _, a := range r.Unlocked {
		m.say(fmt.Sprintf("★ Succès « %s » +%d", a.Name, a.Reward), false)
	}
	return m, tea.Batch(m.loadProfile(), m.loadDuels(), m.loadBoard(), m.loadNest())
}

func (m Model) championPicker() *picker {
	p := &picker{title: "Choisir ton champion"}
	p.items = append(p.items, pickItem{label: "Automatique (le plus fort de ton nid)", value: ""})
	ks := append([]api.Kouak(nil), m.collection...)
	power := func(k api.Kouak) float64 {
		return game.Fighter{Species: species(k.Species), Level: k.Level, Shiny: k.Shiny, Mood: game.Mood(k.Mood)}.Power()
	}
	sort.SliceStable(ks, func(i, j int) bool { return power(ks[i]) > power(ks[j]) })
	for _, k := range ks {
		sp := species(k.Species)
		p.items = append(p.items, pickItem{
			label: fmt.Sprintf("%-20s %s niv.%-2d %-10s puissance %.1f", truncate(kouakName(k), 20), stars(sp.Rarity), k.Level, sp.Element.Icon(), power(k)),
			value: k.Species,
		})
	}
	p.onChoose = func(m Model, it pickItem) (Model, tea.Cmd) {
		m.champion = it.value
		return m, nil
	}
	return p
}

func (m Model) updateDuels(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	opps := m.opponents()
	switch msg.String() {
	case "up", "k":
		m.duelSel = max(0, m.duelSel-1)
	case "down", "j":
		m.duelSel = min(max(len(opps)-1, 0), m.duelSel+1)
	case "c":
		m.picker = m.championPicker()
	case "enter", "d":
		if m.duelSel < len(opps) {
			return m, m.duel(opps[m.duelSel].Username)
		}
	case "v":
		if m.duelSel < len(opps) {
			return m, m.visit(opps[m.duelSel].Username)
		}
	}
	return m, nil
}

func (m Model) viewDuels() string {
	left := []string{sTitle.Render("Adversaires")}
	opps := m.opponents()
	if len(opps) == 0 {
		left = append(left, sMuted.Render("Personne d'autre dans la mare… invite des amis !"))
	}
	height := max(5, m.h-14)
	start := max(0, min(m.duelSel-height/2, len(opps)-height))
	for i := start; i < len(opps) && i < start+height; i++ {
		e := opps[i]
		line := fmt.Sprintf("%-16s %6d", e.Username, e.Value)
		if i == m.duelSel {
			line = sSelected.Render("▸ " + line)
		} else {
			line = "  " + line
		}
		left = append(left, line)
	}
	champ := "automatique"
	if m.champion != "" {
		champ = species(m.champion).Name
	}
	left = append(left, "", "Champion : "+sBold.Render(champ))
	if m.profile != nil {
		left = append(left, fmt.Sprintf("Duels restants aujourd'hui : %d/%d", m.profile.DuelsLeft, game.DuelsPerDay))
	}
	left = append(left, sMuted.Render("Types : Eau > Feu > Plante > Eau/Foudre,"), sMuted.Render("Foudre > Eau, Ombre <> Cosmos (x1.3)"))

	right := []string{}
	if d := m.lastDuel; d != nil {
		right = append(right, m.viewDuelFight(d), "")
	}
	right = append(right, sTitle.Render("Historique"))
	me := ""
	if m.profile != nil {
		me = m.profile.Username
	}
	for i, d := range m.duels {
		if i >= 10 {
			break
		}
		won := (d.Attacker == me) == d.AttackerWon
		res := sBad.Render(fmt.Sprintf("défaite -%d♛", d.Trophies))
		if won {
			res = sGood.Render(fmt.Sprintf("victoire +%d♛", d.Trophies))
		}
		other, dir := d.Defender, "→"
		if d.Defender == me {
			other, dir = d.Attacker, "←"
		}
		right = append(right, fmt.Sprintf("%s %s %-14s %s  %s", sMuted.Render(ago(d.At)), dir, other, res, sMuted.Render(species(d.AttChampion.Species).Name+" vs "+species(d.DefChampion.Species).Name)))
	}
	keys := help(key("↑↓", "adversaire"), key("entrée", "défier"), key("c", "champion"), key("v", "visiter"))
	return columns(4, strings.Join(left, "\n"), strings.Join(right, "\n")) + "\n\n" + keys
}

func (m Model) viewDuelFight(d *duelAnim) string {
	a, b := d.duel.AttChampion, d.duel.DefChampion
	spA, spB := species(a.Species), species(b.Species)
	fighter := func(f api.Fighter, sp *game.Species, who string) string {
		return lipgloss.JoinVertical(lipgloss.Center,
			sBold.Render(who),
			drawKouak(sp, f.Level, f.Shiny, game.Mood(f.Mood), m.frame),
			rarityStyle(sp.Rarity).Render(sp.Name),
			sMuted.Render(fmt.Sprintf("niv.%d · %s · %.1f", f.Level, sp.Element.Icon(), f.Power)))
	}
	var rounds []string
	for i := 0; i < d.shown; i++ {
		r := d.duel.Rounds[i]
		mark := sGood.Render("◀ gagné")
		if !r.AttackerWon {
			mark = sBad.Render("perdu ▶")
		}
		rounds = append(rounds, fmt.Sprintf("Manche %d : %5.1f vs %-5.1f %s", i+1, r.Attacker, r.Defender, mark))
	}
	if d.shown < len(d.duel.Rounds) {
		dots := strings.Repeat(".", (m.frame/2)%4)
		rounds = append(rounds, sWarn.Render("KOUAK ! "+dots))
	} else {
		verdict := sBad.Render(fmt.Sprintf("DÉFAITE… -%d ♛", d.duel.Trophies))
		if d.duel.AttackerWon {
			verdict = sGood.Render(fmt.Sprintf("VICTOIRE ! +%d ♛  +%d %s", d.duel.Trophies, d.duel.Plumes, plume))
		}
		rounds = append(rounds, "", sBold.Render(verdict))
	}
	vs := lipgloss.JoinHorizontal(lipgloss.Center,
		fighter(a, spA, d.duel.Attacker), sTitle.Render("   VS   "), fighter(b, spB, d.duel.Defender))
	return sPanel.Render(vs + "\n" + strings.Join(rounds, "\n"))
}
