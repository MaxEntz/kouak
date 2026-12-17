package tui

import (
	"context"
	"strings"

	"github.com/MaxEntz/kouak/internal/client"
	"github.com/MaxEntz/kouak/internal/game"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type authModel struct {
	server   string
	register bool
	user     textinput.Model
	pass     textinput.Model
	focus    int
	err      string
	busy     bool
}

func newAuth(cfg *client.Config) authModel {
	u := textinput.New()
	u.Placeholder = "pseudo"
	u.CharLimit = 16
	u.SetValue(cfg.Username)
	u.Focus()
	p := textinput.New()
	p.Placeholder = "mot de passe"
	p.EchoMode = textinput.EchoPassword
	p.EchoCharacter = '•'
	p.CharLimit = 128
	a := authModel{server: cfg.Server, user: u, pass: p}
	if cfg.Username != "" {
		a.focus = 1
		a.user.Blur()
		a.pass.Focus()
	}
	return a
}

func (a authModel) update(msg tea.Msg) (authModel, tea.Cmd) {
	var c1, c2 tea.Cmd
	a.user, c1 = a.user.Update(msg)
	a.pass, c2 = a.pass.Update(msg)
	return a, tea.Batch(c1, c2)
}

func (m Model) updateAuth(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	a := &m.auth
	if a.busy {
		return m, nil
	}
	switch msg.String() {
	case "esc":
		return m, tea.Quit
	case "ctrl+n":
		a.register = !a.register
		a.err = ""
		return m, nil
	case "tab", "shift+tab", "up", "down":
		a.focus = 1 - a.focus
		if a.focus == 0 {
			a.user.Focus()
			a.pass.Blur()
		} else {
			a.pass.Focus()
			a.user.Blur()
		}
		return m, nil
	case "enter":
		if a.focus == 0 {
			a.focus = 1
			a.user.Blur()
			a.pass.Focus()
			return m, nil
		}
		user, pass, reg := strings.TrimSpace(a.user.Value()), a.pass.Value(), a.register
		if user == "" || pass == "" {
			a.err = "Pseudo et mot de passe requis."
			return m, nil
		}
		a.busy, a.err = true, ""
		return m, m.call(func(ctx context.Context, c *client.Client) (tea.Msg, error) {
			if reg {
				r, err := c.Register(ctx, user, pass)
				return authMsg(r), err
			}
			r, err := c.Login(ctx, user, pass)
			return authMsg(r), err
		})
	}
	var cmd tea.Cmd
	m.auth, cmd = m.auth.update(msg)
	return m, cmd
}

func (m Model) viewAuth() string {
	a := m.auth
	title := "Connexion"
	other := "pas de compte ? ctrl+n pour t'inscrire"
	if a.register {
		title = "Inscription"
		other = "déjà un compte ? ctrl+n pour te connecter"
	}
	duck, _ := game.SpeciesByID(game.StarterSpecies)
	art := drawKouak(duck, 3, false, game.MoodRavi, m.frame)
	status := ""
	switch {
	case a.busy:
		status = sMuted.Render("Connexion au serveur…")
	case a.err != "":
		status = sBad.Render(a.err)
	}
	form := strings.Join([]string{
		sTitle.Render(title),
		"",
		"Pseudo        " + a.user.View(),
		"Mot de passe  " + a.pass.View(),
		"",
		status,
		"",
		sMuted.Render(other),
		sMuted.Render("serveur : " + a.server + "  (changer : kouak server <ip>)"),
		"",
		help(key("entrée", "valider"), key("tab", "champ suivant"), key("échap", "quitter")),
	}, "\n")
	content := lipgloss.JoinVertical(lipgloss.Center,
		sTitle.Render(logo),
		art,
		"",
		sBox.Padding(1, 3).Render(form),
	)
	return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, content)
}
