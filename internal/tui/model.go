// Package tui is the Bubble Tea terminal interface of the kouak client.
package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MaxEntz/kouak/internal/api"
	"github.com/MaxEntz/kouak/internal/client"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	frameRate      = 150 * time.Millisecond
	refreshEvery   = 30 * time.Second
	requestTimeout = 10 * time.Second
)

type tab int

const (
	tabNest tab = iota
	tabBoosters
	tabDex
	tabShop
	tabBoard
	tabDuels
	tabMare
)

var tabNames = []string{"Nid", "Boosters", "Kouakdex", "Boutique", "Classement", "Duels", "Mare"}

// Messages.
type (
	tickMsg       struct{}
	refreshMsg    struct{}
	errMsg        struct{ err error }
	unauthMsg     struct{}
	authMsg       api.AuthResponse
	profileMsg    api.Profile
	nestMsg       api.NestResponse
	collectionMsg api.CollectionResponse
	boardMsg      api.LeaderboardResponse
	eventsMsg     api.FeedResponse
	duelsMsg      api.DuelsResponse
	openMsg       api.OpenResponse
	duelMsg       api.DuelResponse
	playerMsg     api.PlayerView
	// doneMsg reports a successful action: show text, then reload data.
	doneMsg struct {
		text     string
		unlocked []api.Achievement
	}
)

// Model is the root Bubble Tea model.
type Model struct {
	cfg *client.Config
	c   *client.Client

	w, h   int
	frame  int
	authed bool
	auth   authModel

	tab        tab
	profile    *api.Profile
	nest       *api.NestResponse
	collection []api.Kouak
	board      *api.LeaderboardResponse
	events     []api.Event
	duels      []api.Duel

	toast      string
	toastErr   bool
	toastUntil time.Time
	busy       bool

	// per-tab state
	nestSel    int
	picker     *picker // overlay list (food, assign, champion...)
	renaming   bool
	renameSp   string
	rename     textinput.Model
	boosterSel int
	opening    *openState
	dexSel     int
	shopSel    int
	boardBy    int
	boardSel   int
	visiting   *api.PlayerView
	duelSel    int
	champion   string
	lastDuel   *duelAnim
}

// New creates the root model. If the config has a token, the player
// goes straight to the main screen.
func New(cfg *client.Config) Model {
	ti := textinput.New()
	ti.CharLimit = 20
	ti.Placeholder = "surnom"
	m := Model{
		cfg:    cfg,
		c:      client.New(cfg.Server, cfg.Token),
		authed: cfg.Token != "",
		auth:   newAuth(cfg),
		rename: ti,
	}
	return m
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tick(), textinput.Blink}
	if m.authed {
		cmds = append(cmds, m.loadAll(), refreshLater())
	}
	return tea.Batch(cmds...)
}

func tick() tea.Cmd {
	return tea.Tick(frameRate, func(time.Time) tea.Msg { return tickMsg{} })
}

func refreshLater() tea.Cmd {
	return tea.Tick(refreshEvery, func(time.Time) tea.Msg { return refreshMsg{} })
}

// call runs an API call in the background and converts errors to messages.
func (m Model) call(fn func(ctx context.Context, c *client.Client) (tea.Msg, error)) tea.Cmd {
	c := m.c
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		msg, err := fn(ctx, c)
		if errors.Is(err, client.ErrUnauthorized) {
			return unauthMsg{}
		}
		if err != nil {
			return errMsg{err}
		}
		return msg
	}
}

func (m Model) loadProfile() tea.Cmd {
	return m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		r, err := c.Profile(ctx)
		return profileMsg(r), err
	})
}

func (m Model) loadNest() tea.Cmd {
	return m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		r, err := c.Nest(ctx)
		return nestMsg(r), err
	})
}

func (m Model) loadCollection() tea.Cmd {
	return m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		r, err := c.Collection(ctx)
		return collectionMsg(r), err
	})
}

func (m Model) loadBoard() tea.Cmd {
	by := boards[m.boardBy].id
	return m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		r, err := c.Leaderboard(ctx, by)
		return boardMsg(r), err
	})
}

func (m Model) loadEvents() tea.Cmd {
	return m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		r, err := c.Events(ctx)
		return eventsMsg(r), err
	})
}

func (m Model) loadDuels() tea.Cmd {
	return m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
		r, err := c.Duels(ctx)
		return duelsMsg(r), err
	})
}

func (m Model) loadAll() tea.Cmd {
	return tea.Batch(m.loadProfile(), m.loadNest(), m.loadCollection(), m.loadEvents(), m.loadBoard(), m.loadDuels())
}

func (m *Model) say(text string, isErr bool) {
	m.toast, m.toastErr = text, isErr
	m.toastUntil = time.Now().Add(4 * time.Second)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil
	case tickMsg:
		m.frame++
		if m.opening != nil {
			m.opening.step(m.frame)
		}
		if m.lastDuel != nil {
			m.lastDuel.step(m.frame)
		}
		return m, tick()
	case refreshMsg:
		if !m.authed {
			return m, nil
		}
		return m, tea.Batch(m.loadProfile(), m.loadNest(), m.loadEvents(), refreshLater())
	case unauthMsg:
		m.authed = false
		m.cfg.Token = ""
		m.cfg.Save()
		m.auth = newAuth(m.cfg)
		m.auth.err = "Session expirée, reconnecte-toi."
		return m, nil
	case errMsg:
		m.busy = false
		if m.opening != nil && m.opening.resp == nil {
			m.opening = nil
		}
		if !m.authed {
			m.auth.busy = false
			m.auth.err = msg.err.Error()
			return m, nil
		}
		m.say(msg.err.Error(), true)
		return m, nil
	case authMsg:
		m.cfg.Token, m.cfg.Username = msg.Token, msg.Profile.Username
		if err := m.cfg.Save(); err != nil {
			m.say("Impossible d'enregistrer la session : "+err.Error(), true)
		}
		m.c = client.New(m.cfg.Server, msg.Token)
		m.authed = true
		p := msg.Profile
		m.profile = &p
		m.say("Bienvenue dans la mare, "+p.Username+" !", false)
		return m, tea.Batch(m.loadAll(), refreshLater())
	case profileMsg:
		p := api.Profile(msg)
		m.profile = &p
		return m, nil
	case nestMsg:
		n := api.NestResponse(msg)
		m.nest = &n
		return m, nil
	case collectionMsg:
		m.collection = msg.Kouaks
		return m, nil
	case boardMsg:
		b := api.LeaderboardResponse(msg)
		m.board = &b
		return m, nil
	case eventsMsg:
		m.events = msg.Events
		return m, nil
	case duelsMsg:
		m.duels = msg.Duels
		return m, nil
	case doneMsg:
		m.busy = false
		text := msg.text
		for _, a := range msg.unlocked {
			text += fmt.Sprintf("  ★ Succès « %s » +%d", a.Name, a.Reward)
		}
		if text != "" {
			m.say(text, false)
		}
		return m, tea.Batch(m.loadProfile(), m.loadNest(), m.loadCollection())
	case openMsg:
		return m.onOpen(api.OpenResponse(msg))
	case duelMsg:
		return m.onDuel(api.DuelResponse(msg))
	case playerMsg:
		p := api.PlayerView(msg)
		m.visiting = &p
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if !m.authed {
			return m.updateAuth(msg)
		}
		return m.updateKeys(msg)
	}
	if !m.authed {
		var cmd tea.Cmd
		m.auth, cmd = m.auth.update(msg)
		return m, cmd
	}
	return m, nil
}

// updateKeys routes keys: overlays first, then global keys, then the tab.
func (m Model) updateKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case m.renaming:
		return m.updateRename(msg)
	case m.picker != nil:
		return m.updatePicker(msg)
	case m.opening != nil:
		return m.updateOpening(msg)
	case m.visiting != nil:
		return m.updateVisit(msg)
	}
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "tab", "L":
		m.tab = (m.tab + 1) % tab(len(tabNames))
		return m, m.onTabEnter()
	case "shift+tab", "H":
		m.tab = (m.tab + tab(len(tabNames)) - 1) % tab(len(tabNames))
		return m, m.onTabEnter()
	case "u":
		m.say("Actualisation…", false)
		return m, m.loadAll()
	}
	if s := msg.String(); len(s) == 1 && s[0] >= '1' && s[0] < '1'+byte(len(tabNames)) {
		m.tab = tab(s[0] - '1')
		return m, m.onTabEnter()
	}
	switch m.tab {
	case tabNest:
		return m.updateNest(msg)
	case tabBoosters:
		return m.updateBoosters(msg)
	case tabDex:
		return m.updateDex(msg)
	case tabShop:
		return m.updateShop(msg)
	case tabBoard:
		return m.updateBoard(msg)
	case tabDuels:
		return m.updateDuels(msg)
	case tabMare:
		return m.updateMare(msg)
	}
	return m, nil
}

func (m Model) onTabEnter() tea.Cmd {
	switch m.tab {
	case tabBoard, tabDuels:
		return tea.Batch(m.loadBoard(), m.loadDuels())
	case tabMare:
		return tea.Batch(m.loadEvents(), m.loadProfile())
	case tabDex:
		return m.loadCollection()
	}
	return nil
}

func (m Model) View() string {
	if m.w == 0 {
		return ""
	}
	if !m.authed {
		return m.viewAuth()
	}
	var body string
	switch {
	case m.opening != nil:
		body = m.viewOpening()
	case m.visiting != nil:
		body = m.viewVisit()
	default:
		switch m.tab {
		case tabNest:
			body = m.viewNest()
		case tabBoosters:
			body = m.viewBoosters()
		case tabDex:
			body = m.viewDex()
		case tabShop:
			body = m.viewShop()
		case tabBoard:
			body = m.viewBoard()
		case tabDuels:
			body = m.viewDuels()
		case tabMare:
			body = m.viewMare()
		}
	}
	if m.picker != nil {
		body = m.picker.view()
	}
	if m.renaming {
		body = sPanel.Render(sTitle.Render("Renommer") + "\n\n" + m.rename.View() + "\n\n" +
			help(key("entrée", "valider"), key("échap", "annuler"), sMuted.Render("vide = retirer le surnom")))
	}
	header := m.viewHeader()
	footer := m.viewFooter()
	bodyH := m.h - lipgloss.Height(header) - lipgloss.Height(footer)
	body = lipgloss.NewStyle().Height(max(bodyH, 0)).MaxHeight(max(bodyH, 0)).Render(body)
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m Model) viewHeader() string {
	left := sTitle.Render("≈ KOUAK ≈")
	right := ""
	if p := m.profile; p != nil {
		right = strings.Join([]string{
			sBold.Render(p.Username),
			plumes(p.Plumes),
			sWarn.Render(fmt.Sprintf("♨ %dj", p.Streak)),
			sText.Render(fmt.Sprintf("♛ %d", p.Trophies)),
			sMuted.Render(fmt.Sprintf("score %d", p.Score)),
		}, "  ")
	}
	gap := max(1, m.w-lipgloss.Width(left)-lipgloss.Width(right))
	top := left + strings.Repeat(" ", gap) + right
	var tabs []string
	for i, n := range tabNames {
		label := fmt.Sprintf("%d %s", i+1, n)
		if tab(i) == m.tab {
			tabs = append(tabs, sTabOn.Render(label))
		} else {
			tabs = append(tabs, sTab.Render(label))
		}
	}
	line := sMuted.Render(strings.Repeat("─", max(0, m.w)))
	return top + "\n" + strings.Join(tabs, "") + "\n" + line
}

func (m Model) viewFooter() string {
	line := sMuted.Render(strings.Repeat("─", max(0, m.w)))
	status := ""
	if time.Now().Before(m.toastUntil) && m.toast != "" {
		text := truncate(m.toast, max(m.w-2, 10))
		if m.toastErr {
			status = sBad.Render("✗ " + text)
		} else {
			status = sGood.Render("✓ " + text)
		}
	} else if m.busy {
		status = sMuted.Render("…")
	}
	keys := help(key("1-7/tab", "onglets"), key("u", "actualiser"), key("q", "quitter"))
	return line + "\n" + status + "\n" + keys
}

// picker is a generic overlay list used to choose food, kouaks, etc.
type picker struct {
	title    string
	items    []pickItem
	sel      int
	onChoose func(m Model, it pickItem) (Model, tea.Cmd)
}

type pickItem struct {
	label string
	value string
}

func (p *picker) view() string {
	var b strings.Builder
	b.WriteString(sTitle.Render(p.title) + "\n\n")
	start := max(0, p.sel-12)
	for i := start; i < len(p.items) && i < start+25; i++ {
		if i == p.sel {
			b.WriteString(sSelected.Render("▸ "+p.items[i].label) + "\n")
		} else {
			b.WriteString("  " + p.items[i].label + "\n")
		}
	}
	b.WriteString("\n" + help(key("↑↓", "choisir"), key("entrée", "valider"), key("échap", "annuler")))
	return sPanel.Render(b.String())
}

func (m Model) updatePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := m.picker
	switch msg.String() {
	case "esc", "q":
		m.picker = nil
	case "up", "k":
		p.sel = max(0, p.sel-1)
	case "down", "j":
		p.sel = min(len(p.items)-1, p.sel+1)
	case "enter", " ":
		if len(p.items) == 0 {
			m.picker = nil
			return m, nil
		}
		it := p.items[p.sel]
		m.picker = nil
		return p.onChoose(m, it)
	}
	return m, nil
}

func (m Model) updateRename(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.renaming = false
		return m, nil
	case "enter":
		m.renaming = false
		sp, nick := m.renameSp, m.rename.Value()
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			r, err := c.Rename(ctx, sp, nick)
			return doneMsg{text: r.Message, unlocked: r.Unlocked}, err
		})
	}
	var cmd tea.Cmd
	m.rename, cmd = m.rename.Update(msg)
	return m, cmd
}
